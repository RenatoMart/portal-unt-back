package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"portal-unt-back/internal/contacto"
	"portal-unt-back/internal/content"
	"portal-unt-back/internal/docentes"
	"portal-unt-back/internal/media"
	"portal-unt-back/internal/noticias"
	"portal-unt-back/internal/plan"
	"portal-unt-back/internal/platform/httpx"
	"portal-unt-back/internal/tenant"
)

// ---- Sesión y árbol ----

type nodoEsc struct {
	tenant.NodoEscuela
	Editable bool `json:"editable"`
}
type nodoFac struct {
	ID       int64     `json:"id"`
	Nombre   string    `json:"nombre"`
	Editable bool      `json:"editable"`
	Escuelas []nodoEsc `json:"escuelas"`
}
type nodoUni struct {
	ID         int64     `json:"id"`
	Nombre     string    `json:"nombre"`
	Siglas     string    `json:"siglas"`
	Editable   bool      `json:"editable"`
	Facultades []nodoFac `json:"facultades"`
}

// arbol devuelve solo la parte de la jerarquía que el usuario puede ver o editar.
func (a *API) arbol(w http.ResponseWriter, r *http.Request) {
	u := usuarioDe(r)
	todo, err := a.Tenant.Arbol(r.Context())
	if err != nil {
		a.fallo(w, err)
		return
	}
	out := []nodoUni{}
	for _, un := range todo {
		nu := nodoUni{ID: un.ID, Nombre: un.Nombre, Siglas: un.Siglas, Facultades: []nodoFac{},
			Editable: u.Puede([]tenant.Ambito{{Tipo: tenant.Universidad, ID: un.ID}})}
		for _, fa := range un.Facultades {
			nf := nodoFac{ID: fa.ID, Nombre: fa.Nombre, Escuelas: []nodoEsc{},
				Editable: u.Puede([]tenant.Ambito{{Tipo: tenant.Universidad, ID: un.ID}, {Tipo: tenant.Facultad, ID: fa.ID}})}
			for _, es := range fa.Escuelas {
				ok := u.Puede([]tenant.Ambito{{Tipo: tenant.Universidad, ID: un.ID}, {Tipo: tenant.Facultad, ID: fa.ID}, {Tipo: tenant.Escuela, ID: es.ID}})
				if ok {
					nf.Escuelas = append(nf.Escuelas, nodoEsc{NodoEscuela: es, Editable: true})
				}
			}
			if nf.Editable || len(nf.Escuelas) > 0 {
				nu.Facultades = append(nu.Facultades, nf)
			}
		}
		if nu.Editable || len(nu.Facultades) > 0 {
			out = append(out, nu)
		}
	}
	httpx.JSON(w, http.StatusOK, out)
}

// ---- Contenido por secciones ----

func (a *API) esquemas(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, a.Content.Reg.Lista())
}

func (a *API) contenidoListar(w http.ResponseWriter, r *http.Request) {
	amb, ok := ambitoDePath(w, r)
	if !ok || !a.permitir(w, r, amb) {
		return
	}
	l, err := a.Content.Listar(r.Context(), amb)
	if err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, l)
}

// contenidoCapas entrega la sección en los tres niveles (solo lectura) para la vista previa del panel.
func (a *API) contenidoCapas(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok || !a.permitirEscuela(w, r, id) {
		return
	}
	cadena, err := a.Tenant.Cadena(r.Context(), tenant.Ambito{Tipo: tenant.Escuela, ID: id})
	if err != nil {
		a.fallo(w, err)
		return
	}
	capas, err := a.Content.Capas(r.Context(), cadena, r.PathValue("clave"))
	if err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, capas)
}

func (a *API) contenidoGet(w http.ResponseWriter, r *http.Request) {
	amb, ok := ambitoDePath(w, r)
	if !ok || !a.permitir(w, r, amb) {
		return
	}
	clave := r.PathValue("clave")
	d, err := a.Content.Get(r.Context(), amb, clave)
	if errors.Is(err, tenant.ErrNoEncontrado) { // sección sin contenido propio en este ámbito
		httpx.JSON(w, http.StatusOK, map[string]any{"clave": clave, "datos": nil, "version": 0})
		return
	}
	if err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

func (a *API) contenidoPut(w http.ResponseWriter, r *http.Request) {
	amb, ok := ambitoDePath(w, r)
	if !ok || !a.permitir(w, r, amb) {
		return
	}
	var datos json.RawMessage
	if err := httpx.Decode(r, &datos); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	uid := usuarioDe(r).ID
	esperada := -1 // sin cabecera If-Match no se comprueba (clientes que no manejan versiones)
	if h := strings.Trim(r.Header.Get("If-Match"), `" `); h != "" {
		v, err := strconv.Atoi(h)
		if err != nil || v < 0 {
			httpx.Error(w, http.StatusBadRequest, "If-Match debe ser la versión (número)")
			return
		}
		esperada = v
	}
	if err := a.validarFuentes(r.Context(), amb, r.PathValue("clave"), datos); err != nil {
		a.fallo(w, err)
		return
	}
	d, err := a.Content.Put(r.Context(), amb, r.PathValue("clave"), datos, &uid, esperada)
	if err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarAmbito(amb)
	a.avisarCambio(r, "contenido:"+amb.Tipo+":"+strconv.FormatInt(amb.ID, 10)+":"+r.PathValue("clave"), d.Version, "guardado")
	httpx.JSON(w, http.StatusOK, d)
}

func (a *API) contenidoVersiones(w http.ResponseWriter, r *http.Request) {
	amb, ok := ambitoDePath(w, r)
	if !ok || !a.permitir(w, r, amb) {
		return
	}
	v, err := a.Content.Versiones(r.Context(), amb, r.PathValue("clave"))
	if err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, v)
}

func (a *API) contenidoRevertir(w http.ResponseWriter, r *http.Request) {
	amb, ok := ambitoDePath(w, r)
	if !ok || !a.permitir(w, r, amb) {
		return
	}
	var in struct {
		Version int `json:"version"`
	}
	if err := httpx.Decode(r, &in); err != nil || in.Version < 1 {
		httpx.Error(w, http.StatusBadRequest, "indica la versión a restaurar")
		return
	}
	uid := usuarioDe(r).ID
	d, err := a.Content.Revertir(r.Context(), amb, r.PathValue("clave"), in.Version, &uid)
	if err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarAmbito(amb)
	a.avisarCambio(r, "contenido:"+amb.Tipo+":"+strconv.FormatInt(amb.ID, 10)+":"+r.PathValue("clave"), d.Version, "guardado")
	httpx.JSON(w, http.StatusOK, d)
}

// ---- Archivos ----

func (a *API) mediaListar(w http.ResponseWriter, r *http.Request) {
	amb, ok := ambitoDePath(w, r)
	if !ok || !a.permitir(w, r, amb) {
		return
	}
	l, err := a.Media.List(r.Context(), amb)
	if err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, l)
}

func (a *API) mediaSubir(w http.ResponseWriter, r *http.Request) {
	amb, ok := ambitoDePath(w, r)
	if !ok || !a.permitir(w, r, amb) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 11<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		httpx.Error(w, http.StatusRequestEntityTooLarge, "archivo demasiado grande o formulario inválido")
		return
	}
	f, cab, err := r.FormFile("file")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "falta el campo «file»")
		return
	}
	defer f.Close()
	datos, err := io.ReadAll(io.LimitReader(f, 10<<20+1))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "no se pudo leer el archivo")
		return
	}
	uid := usuarioDe(r).ID
	m, err := a.Media.Guardar(r.Context(), amb, cab.Filename, tipoSubida(r), datos, &uid)
	if err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, m)
}

func (a *API) mediaEliminar(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	m, _, err := a.Media.Get(r.Context(), id)
	if err != nil {
		a.fallo(w, err)
		return
	}
	if !a.permitir(w, r, tenant.Ambito{Tipo: m.AmbitoTipo, ID: m.AmbitoID}) {
		return
	}
	if err := a.Media.Eliminar(r.Context(), id); err != nil {
		a.fallo(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- Docentes ----

func (a *API) docentesListar(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok || !a.permitirEscuela(w, r, id) {
		return
	}
	l, err := a.Docentes.List(r.Context(), id, false)
	if err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, l)
}

func (a *API) docentesCrear(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok || !a.permitirEscuela(w, r, id) {
		return
	}
	var d docentes.Docente
	if err := httpx.Decode(r, &d); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	d.EscuelaID, d.ID = id, 0
	if err := d.Normalizar(); err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := a.Docentes.Create(r.Context(), &d); err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(d.EscuelaID)
	a.avisarLista(r, d.EscuelaID, "docentes")
	httpx.JSON(w, http.StatusCreated, d)
}

// docenteCargado carga el docente y valida el permiso sobre su escuela.
func (a *API) docenteCargado(w http.ResponseWriter, r *http.Request) (*docentes.Docente, bool) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "id inválido")
		return nil, false
	}
	d, err := a.Docentes.Get(r.Context(), id)
	if err != nil {
		a.fallo(w, err)
		return nil, false
	}
	return d, a.permitirEscuela(w, r, d.EscuelaID)
}

func (a *API) docenteGet(w http.ResponseWriter, r *http.Request) {
	if d, ok := a.docenteCargado(w, r); ok {
		httpx.JSON(w, http.StatusOK, d)
	}
}

func (a *API) docenteActualizar(w http.ResponseWriter, r *http.Request) {
	actual, ok := a.docenteCargado(w, r)
	if !ok {
		return
	}
	var d docentes.Docente
	if err := httpx.Decode(r, &d); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	d.ID, d.EscuelaID = actual.ID, actual.EscuelaID
	if err := d.Normalizar(); err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	uid := usuarioDe(r).ID
	if err := a.Docentes.Update(r.Context(), &d, d.Version, &uid); err != nil { // d.Version = la que el editor tenía cargada (0 = sin comprobar)
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(d.EscuelaID)
	a.avisarCambio(r, "docente:"+strconv.FormatInt(d.ID, 10), d.Version, "guardado")
	a.avisarLista(r, d.EscuelaID, "docentes")
	httpx.JSON(w, http.StatusOK, d)
}

func (a *API) docenteEliminar(w http.ResponseWriter, r *http.Request) {
	d, ok := a.docenteCargado(w, r)
	if !ok {
		return
	}
	if err := a.Docentes.Delete(r.Context(), d.ID); err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(d.EscuelaID)
	a.avisarCambio(r, "docente:"+strconv.FormatInt(d.ID, 10), 0, "eliminado")
	a.avisarLista(r, d.EscuelaID, "docentes")
	w.WriteHeader(http.StatusNoContent)
}

// ---- Noticias ----

func (a *API) noticiasListar(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok || !a.permitirEscuela(w, r, id) {
		return
	}
	pagina := httpx.QueryInt(r, "pagina", 1)
	por := min(httpx.QueryInt(r, "por_pagina", 20), 100)
	l, total, err := a.Noticias.List(r.Context(), id, false, por, (pagina-1)*por)
	if err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": l, "meta": map[string]any{"pagina": pagina, "porPagina": por, "total": total}})
}

func (a *API) noticiasCrear(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok || !a.permitirEscuela(w, r, id) {
		return
	}
	var n noticias.Noticia
	if err := httpx.Decode(r, &n); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	n.EscuelaID, n.ID = id, 0
	if err := n.Normalizar(); err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := a.Noticias.Create(r.Context(), &n); err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(n.EscuelaID)
	a.avisarLista(r, n.EscuelaID, "noticias")
	httpx.JSON(w, http.StatusCreated, n)
}

func (a *API) noticiaCargada(w http.ResponseWriter, r *http.Request) (*noticias.Noticia, bool) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "id inválido")
		return nil, false
	}
	n, err := a.Noticias.Get(r.Context(), id)
	if err != nil {
		a.fallo(w, err)
		return nil, false
	}
	return n, a.permitirEscuela(w, r, n.EscuelaID)
}

func (a *API) noticiaGet(w http.ResponseWriter, r *http.Request) {
	if n, ok := a.noticiaCargada(w, r); ok {
		httpx.JSON(w, http.StatusOK, n)
	}
}

func (a *API) noticiaActualizar(w http.ResponseWriter, r *http.Request) {
	actual, ok := a.noticiaCargada(w, r)
	if !ok {
		return
	}
	var n noticias.Noticia
	if err := httpx.Decode(r, &n); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	n.ID, n.EscuelaID = actual.ID, actual.EscuelaID
	if err := n.Normalizar(); err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	uid := usuarioDe(r).ID
	if err := a.Noticias.Update(r.Context(), &n, n.Version, &uid); err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(n.EscuelaID)
	a.avisarCambio(r, "noticia:"+strconv.FormatInt(n.ID, 10), n.Version, "guardado")
	a.avisarLista(r, n.EscuelaID, "noticias")
	httpx.JSON(w, http.StatusOK, n)
}

func (a *API) noticiaEliminar(w http.ResponseWriter, r *http.Request) {
	n, ok := a.noticiaCargada(w, r)
	if !ok {
		return
	}
	if err := a.Noticias.Delete(r.Context(), n.ID); err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(n.EscuelaID)
	a.avisarCambio(r, "noticia:"+strconv.FormatInt(n.ID, 10), 0, "eliminado")
	a.avisarLista(r, n.EscuelaID, "noticias")
	w.WriteHeader(http.StatusNoContent)
}

// ---- Plan de estudios ----

func (a *API) planesListar(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok || !a.permitirEscuela(w, r, id) {
		return
	}
	l, err := a.Plan.ListPlanes(r.Context(), id)
	if err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, l)
}

func (a *API) planesCrear(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok || !a.permitirEscuela(w, r, id) {
		return
	}
	var p plan.Plan
	if err := httpx.Decode(r, &p); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	p.EscuelaID, p.ID, p.Vigente = id, 0, false
	if err := a.Plan.CreatePlan(r.Context(), &p); err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, p)
}

func (a *API) planCargado(w http.ResponseWriter, r *http.Request) (*plan.Plan, bool) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "id inválido")
		return nil, false
	}
	p, err := a.Plan.GetPlan(r.Context(), id)
	if err != nil {
		a.fallo(w, err)
		return nil, false
	}
	return p, a.permitirEscuela(w, r, p.EscuelaID)
}

func (a *API) planGet(w http.ResponseWriter, r *http.Request) {
	if p, ok := a.planCargado(w, r); ok {
		httpx.JSON(w, http.StatusOK, p)
	}
}

func (a *API) planActualizar(w http.ResponseWriter, r *http.Request) {
	actual, ok := a.planCargado(w, r)
	if !ok {
		return
	}
	var p plan.Plan
	if err := httpx.Decode(r, &p); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	p.ID, p.EscuelaID = actual.ID, actual.EscuelaID
	if err := a.Plan.UpdatePlan(r.Context(), &p); err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(actual.EscuelaID)
	httpx.JSON(w, http.StatusOK, p)
}

func (a *API) planEliminar(w http.ResponseWriter, r *http.Request) {
	p, ok := a.planCargado(w, r)
	if !ok {
		return
	}
	if p.Vigente {
		httpx.Error(w, http.StatusConflict, "no se puede eliminar el plan vigente; marca otro como vigente primero")
		return
	}
	if err := a.Plan.DeletePlan(r.Context(), p.ID); err != nil {
		a.fallo(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) planVigente(w http.ResponseWriter, r *http.Request) {
	p, ok := a.planCargado(w, r)
	if !ok {
		return
	}
	if err := a.Plan.SetVigente(r.Context(), p.ID); err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(p.EscuelaID)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) cursosListar(w http.ResponseWriter, r *http.Request) {
	p, ok := a.planCargado(w, r)
	if !ok {
		return
	}
	l, err := a.Plan.Cursos(r.Context(), p.ID)
	if err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, l)
}

func (a *API) cursosCrear(w http.ResponseWriter, r *http.Request) {
	p, ok := a.planCargado(w, r)
	if !ok {
		return
	}
	var c plan.Curso
	if err := httpx.Decode(r, &c); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	c.PlanID, c.ID = p.ID, 0
	if err := c.Normalizar(); err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := a.Plan.CreateCurso(r.Context(), &c); err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(p.EscuelaID)
	httpx.JSON(w, http.StatusCreated, c)
}

func (a *API) cursosImportar(w http.ResponseWriter, r *http.Request) {
	p, ok := a.planCargado(w, r)
	if !ok {
		return
	}
	var items []plan.ImportCurso
	if err := httpx.Decode(r, &items); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := a.Plan.Importar(r.Context(), p.ID, items); err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(p.EscuelaID)
	httpx.JSON(w, http.StatusOK, map[string]any{"importados": len(items)})
}

// cursoCargado carga el curso, comprueba el permiso sobre su escuela y devuelve el id de esa escuela.
func (a *API) cursoCargado(w http.ResponseWriter, r *http.Request) (*plan.Curso, int64, bool) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "id inválido")
		return nil, 0, false
	}
	c, err := a.Plan.GetCurso(r.Context(), id)
	if err != nil {
		a.fallo(w, err)
		return nil, 0, false
	}
	p, err := a.Plan.GetPlan(r.Context(), c.PlanID)
	if err != nil {
		a.fallo(w, err)
		return nil, 0, false
	}
	return c, p.EscuelaID, a.permitirEscuela(w, r, p.EscuelaID)
}

func (a *API) cursoActualizar(w http.ResponseWriter, r *http.Request) {
	actual, escuelaID, ok := a.cursoCargado(w, r)
	if !ok {
		return
	}
	var c plan.Curso
	if err := httpx.Decode(r, &c); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	c.ID, c.PlanID = actual.ID, actual.PlanID
	if err := c.Normalizar(); err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := a.Plan.UpdateCurso(r.Context(), &c); err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(escuelaID)
	httpx.JSON(w, http.StatusOK, c)
}

func (a *API) cursoEliminar(w http.ResponseWriter, r *http.Request) {
	c, escuelaID, ok := a.cursoCargado(w, r)
	if !ok {
		return
	}
	if err := a.Plan.DeleteCurso(r.Context(), c.ID); err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(escuelaID)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) cursoPrerrequisitos(w http.ResponseWriter, r *http.Request) {
	c, escuelaID, ok := a.cursoCargado(w, r)
	if !ok {
		return
	}
	var in struct {
		Requisitos []int64 `json:"requisitos"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := a.Plan.SetPrerrequisitos(r.Context(), c.ID, in.Requisitos); err != nil {
		a.fallo(w, err)
		return
	}
	a.invalidarEscuela(escuelaID)
	httpx.JSON(w, http.StatusOK, map[string]any{"requisitos": in.Requisitos})
}

// ---- Consultas de contacto ----

func (a *API) consultasListar(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok || !a.permitirEscuela(w, r, id) {
		return
	}
	l, err := a.Contacto.List(r.Context(), id, r.URL.Query().Get("estado"))
	if err != nil {
		a.fallo(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, l)
}

func (a *API) consultaActualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	esc, err := a.Contacto.EscuelaDe(r.Context(), id)
	if err != nil {
		a.fallo(w, err)
		return
	}
	if !a.permitirEscuela(w, r, esc) {
		return
	}
	var in struct {
		Estado    string `json:"estado"`
		Respuesta string `json:"respuesta"`
	}
	if err := httpx.Decode(r, &in); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := a.Contacto.CambiarEstado(r.Context(), id, esc, in.Estado, in.Respuesta); err != nil {
		if errors.Is(err, contacto.ErrTransicion) {
			httpx.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		a.fallo(w, err) // los errores internos no se muestran al usuario
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

// tipoSubida: «documento» (solo PDF) o «imagen» (por defecto; nunca PDF).
func tipoSubida(r *http.Request) string {
	if r.URL.Query().Get("tipo") == media.TipoDocumento {
		return media.TipoDocumento
	}
	return media.TipoImagen
}

// validarFuentes comprueba los campos que deben salir de una lista que ya existe en el sistema.
// Hoy: el director de la escuela y el jefe de departamento (sección «autoridades») tienen que ser docentes
// de esa escuela; no se pueden escribir a mano (el panel ofrece una lista, y aquí se exige lo mismo).
// El texto es «grado nombre», igual que lo arma el panel (docenteEtiqueta).
func (a *API) validarFuentes(ctx context.Context, amb tenant.Ambito, clave string, datos json.RawMessage) error {
	if clave != "autoridades" || amb.Tipo != tenant.Escuela {
		return nil
	}
	var in struct {
		Director             *struct{ Nombre string } `json:"director"`
		DirectorDepartamento *struct{ Nombre string } `json:"directorDepartamento"`
	}
	if err := json.Unmarshal(datos, &in); err != nil {
		return nil // la forma del JSON ya la valida el esquema
	}
	elegidos := map[string]string{}
	if in.Director != nil {
		elegidos["director"] = strings.TrimSpace(in.Director.Nombre)
	}
	if in.DirectorDepartamento != nil {
		elegidos["jefe de departamento"] = strings.TrimSpace(in.DirectorDepartamento.Nombre)
	}
	pendientes := false
	for _, n := range elegidos {
		pendientes = pendientes || n != ""
	}
	if !pendientes {
		return nil
	}
	lista, err := a.Docentes.List(ctx, amb.ID, false)
	if err != nil {
		return err
	}
	validos := make(map[string]bool, len(lista)*2)
	for _, d := range lista {
		validos[docentes.Etiqueta(d)] = true
	}
	for campo, nombre := range elegidos {
		if nombre != "" && !validos[nombre] {
			return fmt.Errorf("%w: el %s debe ser un docente de esta escuela; elígelo de la lista", content.ErrEsquema, campo)
		}
	}
	return nil
}
