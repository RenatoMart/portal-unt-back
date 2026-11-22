package media

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"testing"
)

func pngReal(t *testing.T) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestImagenRealSeAcepta(t *testing.T) {
	_, ext, _, err := detectar(pngReal(t), "a.png", TipoImagen)
	if err != nil || ext != ".png" {
		t.Fatalf("ext=%q err=%v", ext, err)
	}
}

func TestPolyglotSeDescartaOSeLimpia(t *testing.T) {
	carga := []byte("<script>alert(1)</script>")
	_, _, salida, err := detectar(append(pngReal(t), carga...), "p.png", TipoImagen)
	if err != nil {
		return // rechazado: también vale
	}
	if bytes.Contains(salida, carga) {
		t.Fatal("la carga escondida sobrevivió")
	}
	// cabecera válida y cuerpo basura: no es una imagen
	if _, _, _, err := detectar(append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte("A"), 600)...), "p.png", TipoImagen); !errors.Is(err, ErrContenido) {
		t.Fatalf("esperaba ErrContenido, fue %v", err)
	}
}

func TestPDFNoEsImagenNiAlRevesPDFActivo(t *testing.T) {
	pdf := []byte("%PDF-1.4\n1 0 obj<<>>endobj\n%%EOF")
	if _, _, _, err := detectar(pdf, "x.png", TipoImagen); !errors.Is(err, ErrTipo) {
		t.Fatalf("un PDF no debe pasar como imagen: %v", err)
	}
	if _, _, _, err := detectar(pdf, "x.pdf", TipoDocumento); err != nil {
		t.Fatalf("PDF limpio rechazado: %v", err)
	}
	malo := []byte("%PDF-1.4\n1 0 obj<</OpenAction<</S/JavaScript/JS(app.alert(1))>>>>endobj")
	if _, _, _, err := detectar(malo, "x.pdf", TipoDocumento); !errors.Is(err, ErrPDFActivo) {
		t.Fatalf("PDF con JS debe rechazarse: %v", err)
	}
	if _, _, _, err := detectar(pngReal(t), "x.png", TipoDocumento); !errors.Is(err, ErrTipo) {
		t.Fatalf("una imagen no es documento: %v", err)
	}
}

func TestSVG(t *testing.T) {
	bueno := `<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`
	if _, _, _, err := detectar([]byte(bueno), "a.svg", TipoImagen); err != nil {
		t.Fatalf("svg limpio rechazado: %v", err)
	}
	for _, m := range []string{
		`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><a href="javascript:alert(1)"><rect/></a></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><div/></foreignObject></svg>`,
		`<!DOCTYPE svg [<!ENTITY x SYSTEM "file:///etc/passwd">]><svg xmlns="http://www.w3.org/2000/svg">&x;</svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><image href="http://evil/x.png"/></svg>`,
	} {
		if _, _, _, err := detectar([]byte(m), "a.svg", TipoImagen); err == nil {
			t.Errorf("svg peligroso aceptado: %s", m)
		}
	}
}
