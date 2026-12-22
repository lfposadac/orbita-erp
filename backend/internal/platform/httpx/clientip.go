package httpx

import (
	"context"
	"net"
	"net/http"
	"strings"
)

type ipKey struct{}
type uaKey struct{}

// ClientIP guarda en el contexto la IP real del cliente.
//
// Sin proxy de confianza se usa RemoteAddr: los encabezados X-Forwarded-For,
// X-Real-IP y True-Client-IP los controla el cliente y permitirían saltarse el
// rate limiting con solo cambiarlos en cada petición.
//
// Con trustProxy (la API detrás de nginx o del balanceador de Render) se usa la
// ÚLTIMA entrada de X-Forwarded-For: la agrega nuestro proxy con la IP que vio.
// Las anteriores pueden venir falsificadas por el cliente.
//
// header, si no está vacío, nombra un encabezado que pone la plataforma y el
// cliente no puede falsificar (Render: True-Client-IP, que fija Cloudflare en
// el borde). Tiene prioridad sobre X-Forwarded-For, porque en Render el último
// salto de esa lista es un proxy interno (10.x) y no el visitante.
func ClientIP(trustProxy bool, header string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := remoteIP(r.RemoteAddr)
			if v := strings.TrimSpace(r.Header.Get(header)); header != "" && net.ParseIP(v) != nil {
				ip = v
			} else if trustProxy {
				if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
					parts := strings.Split(xff, ",")
					if last := strings.TrimSpace(parts[len(parts)-1]); net.ParseIP(last) != nil {
						ip = last
					}
				}
			}
			ctx := context.WithValue(r.Context(), ipKey{}, ip)
			// El user agent queda para la bitácora de seguridad, recortado.
			ctx = context.WithValue(ctx, uaKey{}, Trim(r.UserAgent(), 300))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// IP devuelve la IP del cliente calculada por ClientIP.
func IP(r *http.Request) string {
	if ip, ok := r.Context().Value(ipKey{}).(string); ok && ip != "" {
		return ip
	}
	return remoteIP(r.RemoteAddr)
}

// origin devuelve IP y user agent guardados en el contexto (o nil para SQL).
func origin(ctx context.Context) (ip, ua any) {
	if v, ok := ctx.Value(ipKey{}).(string); ok && net.ParseIP(v) != nil {
		ip = v
	}
	if v, ok := ctx.Value(uaKey{}).(string); ok && v != "" {
		ua = v
	}
	return ip, ua
}

func remoteIP(addr string) string {
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return addr
}

// Origin expone IP y user agent de la petición para guardarlos como evidencia
// (consentimientos, eventos de seguridad). nil cuando no hay dato válido.
func Origin(ctx context.Context) (ip, ua any) { return origin(ctx) }
