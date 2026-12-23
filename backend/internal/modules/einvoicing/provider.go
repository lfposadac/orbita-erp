package einvoicing

import (
	"context"
	"errors"
	"fmt"
)

// Provider es el proveedor tecnológico autorizado por la DIAN que firma el XML
// con el certificado digital del emisor, lo transmite y devuelve la validación.
// Órbita genera el número, el CUFE y el XML; el proveedor hace el resto.
//
// Para agregar uno: implementar esta interfaz en un archivo propio, registrarlo
// en NewProvider y en config.EInvoiceProviders, y documentar sus variables de
// entorno en docs/einvoicing.md.
type Provider interface {
	// Name identifica al proveedor en la base de datos y en los registros.
	Name() string
	// Send transmite la factura. Debe ser idempotente por número y CUFE: un
	// reintento de la misma factura no crea otro documento.
	Send(ctx context.Context, s Submission) (Receipt, error)
}

// Submission es lo que se le entrega al proveedor.
type Submission struct {
	TenantID    string
	IssuerNIT   string
	Number      string
	CUFE        string
	Environment string
	XML         []byte
}

// Estados de una factura electrónica.
const (
	StatusGenerated = "generated" // número, CUFE y XML listos; sin transmitir
	StatusSent      = "sent"      // el proveedor la recibió; validación pendiente
	StatusAccepted  = "accepted"  // la DIAN la validó
	StatusRejected  = "rejected"  // la DIAN la rechazó; ver el mensaje
)

// Receipt es la respuesta del proveedor.
type Receipt struct {
	Status    string // sent, accepted o rejected
	Reference string // identificador del proveedor (trackId, etc.)
	Message   string // detalle legible, por ejemplo las reglas rechazadas
}

// ErrNoProvider indica que la empresa genera facturas pero no tiene a quién enviarlas.
var ErrNoProvider = errors.New("no hay proveedor tecnológico configurado")

// none es el proveedor por defecto: Órbita genera el documento y lo deja listo
// para enviarlo; nada sale del servidor.
type none struct{}

func (none) Name() string { return "none" }

func (none) Send(context.Context, Submission) (Receipt, error) { return Receipt{}, ErrNoProvider }

// NewProvider devuelve el proveedor configurado en EINVOICE_PROVIDER.
func NewProvider(name string) (Provider, error) {
	switch name {
	case "", "none":
		return none{}, nil
	default:
		return nil, fmt.Errorf("proveedor de facturación electrónica desconocido: %q", name)
	}
}

// validReceipt descarta respuestas de proveedor con un estado que Órbita no conoce.
func validReceipt(r Receipt) bool {
	return r.Status == StatusSent || r.Status == StatusAccepted || r.Status == StatusRejected
}
