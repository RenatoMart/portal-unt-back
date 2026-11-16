package auth

import (
	"github.com/golang-jwt/jwt/v5"
	"testing"
	"time"

	"portal-unt-back/internal/tenant"
)

var cadenaInformatica = []tenant.Ambito{{Tipo: "universidad", ID: 1}, {Tipo: "facultad", ID: 1}, {Tipo: "escuela", ID: 1}}

func TestPuede(t *testing.T) {
	casos := []struct {
		nombre string
		roles  []Rol
		cadena []tenant.Ambito
		quiere bool
	}{
		{"superadmin edita todo", []Rol{{"superadmin", "universidad", 1}}, cadenaInformatica, true},
		{"editor de la escuela", []Rol{{"editor", "escuela", 1}}, cadenaInformatica, true},
		{"admin de la facultad hereda a sus escuelas", []Rol{{"admin", "facultad", 1}}, cadenaInformatica, true},
		{"editor de otra escuela no puede", []Rol{{"editor", "escuela", 2}}, cadenaInformatica, false},
		{"admin de otra facultad no puede", []Rol{{"admin", "facultad", 2}}, cadenaInformatica, false},
		{"admin de escuela no edita la facultad", []Rol{{"admin", "escuela", 1}}, cadenaInformatica[:2], false},
		{"sin roles no puede nada", nil, cadenaInformatica, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			u := &Usuario{Roles: c.roles}
			if got := u.Puede(c.cadena); got != c.quiere {
				t.Fatalf("Puede = %v, esperaba %v", got, c.quiere)
			}
		})
	}
}

func nuevosTokens() Tokens {
	return Tokens{Secreto: []byte("secreto-de-prueba-de-al-menos-32-caracteres!!"), Inactividad: 30 * time.Minute, Maxima: 12 * time.Hour}
}

func TestTokens(t *testing.T) {
	tk := nuevosTokens()
	token, _, err := tk.Emitir(42, time.Now(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if s, err := tk.Verificar(token); err != nil || s.UsuarioID != 42 {
		t.Fatalf("token válido rechazado: %+v err=%v", s, err)
	}
	otro := nuevosTokens()
	otro.Secreto = []byte("otro-secreto-distinto-y-tambien-largo-123456")
	if _, err := otro.Verificar(token); err == nil {
		t.Fatal("un token firmado con otro secreto debe rechazarse")
	}
	viejo := tk
	viejo.Inactividad = -time.Minute
	vencido, _, _ := viejo.Emitir(1, time.Now(), 0)
	if _, err := tk.Verificar(vencido); err == nil {
		t.Fatal("un token vencido debe rechazarse")
	}
	if _, err := tk.Verificar("basura"); err == nil {
		t.Fatal("un token mal formado debe rechazarse")
	}
}

// «alg: none» y otros algoritmos NO deben aceptarse nunca.
func TestTokenAlgNoneRechazado(t *testing.T) {
	tk := nuevosTokens()
	sinFirma := jwt.NewWithClaims(jwt.SigningMethodNone, reclamos{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "1", Issuer: emisor, Audience: jwt.ClaimStrings{audiencia}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))},
		Inicio:           time.Now().Unix(),
	})
	s, err := sinFirma.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tk.Verificar(s); err == nil {
		t.Fatal("un token sin firma (alg none) debe rechazarse")
	}
	hs512 := jwt.NewWithClaims(jwt.SigningMethodHS512, reclamos{
		RegisteredClaims: jwt.RegisteredClaims{Subject: "1", Issuer: emisor, Audience: jwt.ClaimStrings{audiencia}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))},
		Inicio:           time.Now().Unix(),
	})
	s, _ = hs512.SignedString(tk.Secreto)
	if _, err := tk.Verificar(s); err == nil {
		t.Fatal("solo se acepta HS256")
	}
}

func TestTokenEmisorYAudiencia(t *testing.T) {
	tk := nuevosTokens()
	for nombre, c := range map[string]reclamos{
		"emisor ajeno":    {RegisteredClaims: jwt.RegisteredClaims{Subject: "1", Issuer: "otro", Audience: jwt.ClaimStrings{audiencia}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}, Inicio: time.Now().Unix()},
		"audiencia ajena": {RegisteredClaims: jwt.RegisteredClaims{Subject: "1", Issuer: emisor, Audience: jwt.ClaimStrings{"otra"}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}, Inicio: time.Now().Unix()},
		"sin expiración":  {RegisteredClaims: jwt.RegisteredClaims{Subject: "1", Issuer: emisor, Audience: jwt.ClaimStrings{audiencia}}, Inicio: time.Now().Unix()},
	} {
		s, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(tk.Secreto)
		if _, err := tk.Verificar(s); err == nil {
			t.Errorf("%s: debe rechazarse", nombre)
		}
	}
}

func TestSesionTopeAbsoluto(t *testing.T) {
	tk := nuevosTokens()
	inicio := time.Now().Add(-11*time.Hour - 50*time.Minute) // casi en el tope de 12 h
	_, exp, _ := tk.Emitir(1, inicio, 0)
	if exp.After(inicio.Add(tk.Maxima)) {
		t.Fatalf("el token no puede vivir más allá del tope absoluto: %v", exp)
	}
}

func TestCSRF(t *testing.T) {
	tk := nuevosTokens()
	ses := Sesion{UsuarioID: 7, Inicio: time.Now()}
	ok := tk.CSRF(ses)
	if !tk.CSRFValido(ses, ok) {
		t.Fatal("el token CSRF propio debe valer")
	}
	if tk.CSRFValido(ses, "") || tk.CSRFValido(ses, "x") {
		t.Fatal("un CSRF vacío o ajeno debe rechazarse")
	}
	if tk.CSRFValido(Sesion{UsuarioID: 8, Inicio: ses.Inicio}, ok) {
		t.Fatal("el CSRF de otra sesión/usuario no debe valer")
	}
}

func TestTokenLlevaLaVersionDeSesion(t *testing.T) {
	tk := Tokens{Secreto: []byte("secreto-de-prueba-de-al-menos-32-caracteres"), Inactividad: time.Minute, Maxima: time.Hour}
	token, _, err := tk.Emitir(7, time.Now(), 3)
	if err != nil {
		t.Fatal(err)
	}
	s, err := tk.Verificar(token)
	if err != nil || s.Version != 3 {
		t.Fatalf("la versión debe viajar en el token: %+v %v", s, err)
	}
	// Un token sin versión (emitido antes de existir esta función) se lee como versión 0.
	if viejo, _, _ := tk.Emitir(7, time.Now(), 0); viejo == "" {
		t.Fatal("no se emitió el token")
	}
}
