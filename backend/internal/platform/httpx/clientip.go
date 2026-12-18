package httpx

import (
	"context"
	"net"
	"net/http"
	"strings"
)

type ipKey struct{}

// ClientIP guarda en el contexto la IP real del cliente.
//
// Sin proxy de confianza se usa RemoteAddr: los encabezados X-Forwarded-For,
// X-Real-IP y True-Client-IP los controla el cliente y permitirían saltarse el
// rate limiting con solo cambiarlos en cada petición.
//
// Con trustProxy (la API detrás de nginx o del balanceador de Render) se usa la
// ÚLTIMA entrada de X-Forwarded-For: la agrega nuestro proxy con la IP que vio.
// Las anteriores pueden venir falsificadas por el cliente.
func ClientIP(trustProxy bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := remoteIP(r.RemoteAddr)
			if trustProxy {
				if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
					parts := strings.Split(xff, ",")
					if last := strings.TrimSpace(parts[len(parts)-1]); net.ParseIP(last) != nil {
						ip = last
					}
				}
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ipKey{}, ip)))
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

func remoteIP(addr string) string {
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return addr
}
