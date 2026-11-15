package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"portal-unt-back/internal/contacto"
	"portal-unt-back/internal/platform/httpx"
)

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := a.DB.Ping(ctx); err != nil {
		httpx.Error(w, http.StatusServiceUnavailable, "base de datos no disponible")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

// perfilPublico entrega el paquete completo de la escuela en una sola petición, con ETag.
func (a *API) perfilPublico(w http.ResponseWriter, r *http.Request) {
	p, err := a.Perfil.Obtener(r.Context(), r.PathValue("slug"))
	if err != nil {
		a.fallo(w, err)
		return
	}
	w.Header().Set("ETag", p.ETag)
	w.Header().Set("Cache-Control", "public, no-cache")
	if r.Header.Get("If-None-Match") == p.ETag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Add("Vary", "Accept-Encoding")
	// Se envía la copia ya comprimida (el middleware Gzip no vuelve a comprimir si ve Content-Encoding).
	if len(p.Gzip) > 0 && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") && r.Header.Get("Range") == "" {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Length", strconv.Itoa(len(p.Gzip)))
		_, _ = w.Write(p.Gzip)
		return
	}
	_, _ = w.Write(p.Cuerpo)
}

func (a *API) noticiasPublicas(w http.ResponseWriter, r *http.Request) {
	esc, err := a.Tenant.EscuelaBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		a.fallo(w, err)
		return
	}
	pagina := min(httpx.QueryInt(r, "pagina", 1), 10000)
	por := min(httpx.QueryInt(r, "por_pagina", 12), 50)
	clave := "lista|" + strconv.FormatInt(esc.ID, 10) + "|" + strconv.Itoa(pagina) + "|" + strconv.Itoa(por)
	if a.servirPublica(w, clave) {
		return
	}
	lista, total, err := a.Noticias.List(r.Context(), esc.ID, true, por, (pagina-1)*por)
	if err != nil {
		a.fallo(w, err)
		return
	}
	data := make([]map[string]any, 0, len(lista))
	for _, n := range lista {
		data = append(data, n.Publico())
	}
	a.guardarPublica(w, clave, map[string]any{
		"data": data, "meta": map[string]any{"pagina": pagina, "porPagina": por, "total": total},
	})
}

// Las noticias públicas se recuerdan 60 s (y se descartan al instante cuando alguien guarda algo en el panel):
// una avalancha de visitas no llega a la base de datos.
func (a *API) servirPublica(w http.ResponseWriter, clave string) bool {
	cuerpo, ok := a.publicas.Get(clave)
	if !ok {
		return false
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(cuerpo)
	return true
}

func (a *API) guardarPublica(w http.ResponseWriter, clave string, v any) {
	cuerpo, err := json.Marshal(v)
	if err != nil {
		a.fallo(w, err)
		return
	}
	a.publicas.Set(clave, cuerpo, 60*time.Second)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(cuerpo)
}

func (a *API) noticiaPublica(w http.ResponseWriter, r *http.Request) {
	esc, err := a.Tenant.EscuelaBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		a.fallo(w, err)
		return
	}
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	clave := "una|" + strconv.FormatInt(esc.ID, 10) + "|" + strconv.FormatInt(id, 10)
	if a.servirPublica(w, clave) {
		return
	}
	n, err := a.Noticias.Get(r.Context(), id)
	if err != nil || n.EscuelaID != esc.ID || !n.Publicada {
		httpx.Error(w, http.StatusNotFound, "no encontrado")
		return
	}
	a.guardarPublica(w, clave, map[string]any{"data": n.Publico()})
}

// crearConsulta recibe el formulario de contacto (honeypot + límite por IP).
func (a *API) crearConsulta(w http.ResponseWriter, r *http.Request) {
	esc, err := a.Tenant.EscuelaBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		a.fallo(w, err)
		return
	}
	if !a.limContacto.Permitir(httpx.IP(r)) {
		httpx.Error(w, http.StatusTooManyRequests, "demasiados envíos, intenta más tarde")
		return
	}
	var e contacto.Entrada
	if err := httpx.Decode(r, &e); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if e.SitioWeb != "" { // bot: se responde igual para no darle pistas
		httpx.JSON(w, http.StatusCreated, map[string]any{"ok": true})
		return
	}
	if err := e.Validar(); err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := a.Contacto.Crear(r.Context(), esc.ID, e); err != nil {
		a.fallo(w, err)
		return
	}
	a.respuestas.Clear() // llegó una consulta nueva: las listas del panel ya no valen
	httpx.JSON(w, http.StatusCreated, map[string]any{"ok": true})
}
