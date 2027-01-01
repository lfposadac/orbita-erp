package einvoicing

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"orbita/internal/platform/httpx"
)

// ---------- datos fiscales y resoluciones ----------

type Profile struct {
	profileReq
	// SoftwarePINSet dice si ya se registró el PIN del software; el PIN no se devuelve.
	SoftwarePINSet bool      `json:"software_pin_set"`
	CreditNoteNext int64     `json:"credit_note_next"`
	DebitNoteNext  int64     `json:"debit_note_next"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type BillingResolution struct {
	ID               string          `json:"id"`
	ResolutionNumber string          `json:"resolution_number"`
	Prefix           string          `json:"prefix"`
	FromNumber       int64           `json:"from_number"`
	ToNumber         int64           `json:"to_number"`
	NextNumber       int64           `json:"next_number"`
	ValidFrom        string          `json:"valid_from"`
	ValidTo          string          `json:"valid_to"`
	Active           bool            `json:"active"`
	CreatedAt        time.Time       `json:"created_at"`
	State            ResolutionState `json:"state"`
}

type Settings struct {
	Profile            *Profile            `json:"profile"`
	Provider           string              `json:"provider"`
	ProviderConfigured bool                `json:"provider_configured"`
	Resolutions        []BillingResolution `json:"resolutions"`
}

func requireManage(r *http.Request) error {
	if !httpx.Principal(r).Role.CanManage() {
		return httpx.Errf(http.StatusForbidden, "solo owner o admin")
	}
	return nil
}

const profileCols = `nit, dv, legal_name, person_type, tax_level_codes, tax_scheme, address, city, city_code,
	department, department_code, postal_code, phone, email, environment, credit_note_prefix, software_pin IS NOT NULL,
	credit_note_next, debit_note_prefix, debit_note_next, updated_at`

func scanProfile(row pgx.Row) (*Profile, error) {
	var p Profile
	err := row.Scan(&p.NIT, &p.DV, &p.LegalName, &p.PersonType, &p.TaxLevelCodes, &p.TaxScheme, &p.Address, &p.City, &p.CityCode,
		&p.Department, &p.DepartmentCode, &p.PostalCode, &p.Phone, &p.Email, &p.Environment, &p.CreditNotePrefix, &p.SoftwarePINSet,
		&p.CreditNoteNext, &p.DebitNotePrefix, &p.DebitNoteNext, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &p, err
}

func (h *Handler) loadProfile(ctx context.Context, q httpx.Querier, tenantID string) (*Profile, error) {
	return scanProfile(q.QueryRow(ctx, `SELECT `+profileCols+` FROM einvoice_profiles WHERE tenant_id=$1`, tenantID))
}

func (h *Handler) listResolutions(ctx context.Context, tenantID string) ([]BillingResolution, error) {
	rows, err := h.DB.Query(ctx, `SELECT id, resolution_number, prefix, from_number, to_number, next_number,
		valid_from, valid_to, active, created_at FROM billing_resolutions WHERE tenant_id=$1 ORDER BY active DESC, created_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	today := h.Now().In(colombia)
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (BillingResolution, error) {
		var x BillingResolution
		var from, to time.Time
		err := row.Scan(&x.ID, &x.ResolutionNumber, &x.Prefix, &x.FromNumber, &x.ToNumber, &x.NextNumber, &from, &to, &x.Active, &x.CreatedAt)
		x.ValidFrom, x.ValidTo = from.Format(time.DateOnly), to.Format(time.DateOnly)
		x.State = resolutionState(today, x.FromNumber, x.ToNumber, x.NextNumber, from, to)
		return x, err
	})
}

func (h *Handler) settings(ctx context.Context, tenantID string) (Settings, error) {
	s := Settings{Provider: h.provider.Name(), ProviderConfigured: h.provider.Name() != "none"}
	var err error
	if s.Profile, err = h.loadProfile(ctx, h.DB, tenantID); err != nil {
		return s, err
	}
	s.Resolutions, err = h.listResolutions(ctx, tenantID)
	return s, err
}

func (h *Handler) getSettings(w http.ResponseWriter, r *http.Request) {
	if err := requireManage(r); err != nil {
		h.Fail(w, r, err)
		return
	}
	s, err := h.settings(r.Context(), httpx.Principal(r).TenantID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, s)
}

func (h *Handler) saveProfile(w http.ResponseWriter, r *http.Request) {
	if err := requireManage(r); err != nil {
		h.Fail(w, r, err)
		return
	}
	p := httpx.Principal(r)
	var req profileReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := normalizeProfile(&req); err != nil {
		h.Fail(w, r, err)
		return
	}
	// El PIN se cifra como la clave técnica; vacío conserva el que había.
	var pin []byte
	if req.SoftwarePIN != "" {
		sealed, err := h.box.Seal([]byte(req.SoftwarePIN), softwarePINAAD(p.TenantID))
		if err != nil {
			h.Fail(w, r, err)
			return
		}
		pin = sealed
	}
	_, err := h.DB.Exec(r.Context(), `INSERT INTO einvoice_profiles (tenant_id, nit, dv, legal_name, person_type, tax_level_codes,
		tax_scheme, address, city, city_code, department, department_code, postal_code, phone, email, environment,
		credit_note_prefix, software_pin, debit_note_prefix)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
		ON CONFLICT (tenant_id) DO UPDATE SET nit=$2, dv=$3, legal_name=$4, person_type=$5, tax_level_codes=$6, tax_scheme=$7,
		address=$8, city=$9, city_code=$10, department=$11, department_code=$12, postal_code=$13, phone=$14, email=$15,
		environment=$16, credit_note_prefix=$17, software_pin=COALESCE($18, einvoice_profiles.software_pin),
		debit_note_prefix=$19, updated_at=now()`,
		p.TenantID, req.NIT, req.DV, req.LegalName, req.PersonType, req.TaxLevelCodes, req.TaxScheme, req.Address, req.City,
		req.CityCode, req.Department, req.DepartmentCode, req.PostalCode, req.Phone, req.Email, req.Environment,
		req.CreditNotePrefix, pin, req.DebitNotePrefix)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	// La bitácora no guarda datos de la empresa, solo que cambiaron y el ambiente.
	h.Audit(r.Context(), h.DB, p, "update", "einvoice_profile", "", map[string]any{"environment": req.Environment,
		"pin_updated": req.SoftwarePIN != ""})
	h.getSettings(w, r)
}

// techKeyAAD ata la clave técnica cifrada a su empresa: copiada a otra fila, no se descifra.
func techKeyAAD(tenantID string) []byte { return []byte("einvoicing/technical-key:" + tenantID) }

// softwarePINAAD hace lo mismo con el PIN del software.
func softwarePINAAD(tenantID string) []byte { return []byte("einvoicing/software-pin:" + tenantID) }

func (h *Handler) createResolution(w http.ResponseWriter, r *http.Request) {
	if err := requireManage(r); err != nil {
		h.Fail(w, r, err)
		return
	}
	p := httpx.Principal(r)
	var req resolutionReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := normalizeResolution(&req); err != nil {
		h.Fail(w, r, err)
		return
	}
	sealed, err := h.box.Seal([]byte(req.TechnicalKey), techKeyAAD(p.TenantID))
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	active := req.Active == nil || *req.Active
	var id string
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		if active {
			if _, err := tx.Exec(r.Context(), `UPDATE billing_resolutions SET active=false WHERE tenant_id=$1 AND active`, p.TenantID); err != nil {
				return err
			}
		}
		err := tx.QueryRow(r.Context(), `INSERT INTO billing_resolutions (tenant_id, resolution_number, prefix, from_number, to_number,
			next_number, valid_from, valid_to, technical_key, active) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
			p.TenantID, req.ResolutionNumber, req.Prefix, req.FromNumber, req.ToNumber, *req.NextNumber, req.ValidFrom, req.ValidTo,
			sealed, active).Scan(&id)
		if err != nil {
			return err
		}
		h.Audit(r.Context(), tx, p, "create", "billing_resolution", id, map[string]any{"prefix": req.Prefix, "active": active})
		return nil
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	s, err := h.settings(r.Context(), p.TenantID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, s)
}

func (h *Handler) updateResolution(w http.ResponseWriter, r *http.Request) {
	if err := requireManage(r); err != nil {
		h.Fail(w, r, err)
		return
	}
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req struct {
		Active *bool `json:"active"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if req.Active == nil {
		h.Fail(w, r, httpx.Errf(http.StatusBadRequest, "indica si la resolución queda activa"))
		return
	}
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		if *req.Active {
			if _, err := tx.Exec(r.Context(), `UPDATE billing_resolutions SET active=false WHERE tenant_id=$1 AND active AND id<>$2`, p.TenantID, id); err != nil {
				return err
			}
		}
		tag, err := tx.Exec(r.Context(), `UPDATE billing_resolutions SET active=$3 WHERE id=$1 AND tenant_id=$2`, id, p.TenantID, *req.Active)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		h.Audit(r.Context(), tx, p, "update", "billing_resolution", id, map[string]bool{"active": *req.Active})
		return nil
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	s, err := h.settings(r.Context(), p.TenantID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, s)
}

// ---------- factura electrónica ----------

type ResolutionRef struct {
	Number     string `json:"number"`
	Prefix     string `json:"prefix"`
	FromNumber int64  `json:"from_number"`
	ToNumber   int64  `json:"to_number"`
	ValidFrom  string `json:"valid_from"`
	ValidTo    string `json:"valid_to"`
}

type Issuer struct {
	LegalName     string `json:"legal_name"`
	NIT           string `json:"nit"`
	DV            string `json:"dv"`
	TaxLevelCodes string `json:"tax_level_codes"`
	Address       string `json:"address"`
	City          string `json:"city"`
	Department    string `json:"department"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
}

// Correction es la factura electrónica que corrige una nota crédito o débito.
type Correction struct {
	Concept       int    `json:"concept"`
	InvoiceNumber string `json:"invoice_number"`
	InvoiceCUFE   string `json:"invoice_cufe"`
}

type EInvoice struct {
	DocumentID string `json:"document_id"`
	// DocType es invoice (factura, con CUFE), credit_note o debit_note (notas, con CUDE en cufe).
	DocType     string    `json:"doc_type"`
	Number      string    `json:"number"`
	CUFE        string    `json:"cufe"`
	Status      string    `json:"status"`
	Environment string    `json:"environment"`
	IssuedAt    time.Time `json:"issued_at"`
	Provider    string    `json:"provider"`
	ProviderRef string    `json:"provider_ref"`
	Message     string    `json:"message"`
	QRURL       string    `json:"qr_url"`
	// Resolution es la numeración de una factura; las notas no la tienen.
	Resolution *ResolutionRef `json:"resolution"`
	Correction *Correction    `json:"correction"`
	Issuer     *Issuer        `json:"issuer"`
}

func (h *Handler) load(ctx context.Context, q httpx.Querier, tenantID, docID string) (EInvoice, error) {
	var e EInvoice
	var res struct {
		number, prefix *string
		from, to       *int64
		validFrom      *time.Time
		validTo        *time.Time
	}
	var concept *int
	var refNumber, refCUFE *string
	err := q.QueryRow(ctx, `SELECT e.document_id, e.doc_type, e.number, e.cufe, e.status, e.environment, e.issued_at, e.provider,
		e.provider_ref, e.message, r.resolution_number, r.prefix, r.from_number, r.to_number, r.valid_from, r.valid_to,
		e.discrepancy_code, ref.number, ref.cufe
		FROM einvoices e
		LEFT JOIN billing_resolutions r ON r.id=e.resolution_id
		LEFT JOIN einvoices ref ON ref.id=e.reference_id AND ref.tenant_id=e.tenant_id
		WHERE e.document_id=$1 AND e.tenant_id=$2`, docID, tenantID).Scan(&e.DocumentID, &e.DocType, &e.Number, &e.CUFE, &e.Status,
		&e.Environment, &e.IssuedAt, &e.Provider, &e.ProviderRef, &e.Message, &res.number, &res.prefix, &res.from, &res.to,
		&res.validFrom, &res.validTo, &concept, &refNumber, &refCUFE)
	if err != nil {
		return e, err
	}
	if res.number != nil {
		e.Resolution = &ResolutionRef{Number: *res.number, Prefix: *res.prefix, FromNumber: *res.from, ToNumber: *res.to,
			ValidFrom: res.validFrom.Format(time.DateOnly), ValidTo: res.validTo.Format(time.DateOnly)}
	}
	if concept != nil && refNumber != nil {
		e.Correction = &Correction{Concept: *concept, InvoiceNumber: *refNumber, InvoiceCUFE: *refCUFE}
	}
	e.QRURL = QRURL(e.Environment, e.CUFE)
	prof, err := h.loadProfile(ctx, q, tenantID)
	if err != nil {
		return e, err
	}
	if prof != nil {
		e.Issuer = &Issuer{LegalName: prof.LegalName, NIT: prof.NIT, DV: prof.DV, TaxLevelCodes: prof.TaxLevelCodes, Address: prof.Address,
			City: prof.City, Department: prof.Department, Phone: prof.Phone, Email: prof.Email}
	}
	return e, nil
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	e, err := h.load(r.Context(), h.DB, httpx.Principal(r).TenantID, id)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, e)
}

func (h *Handler) getXML(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var number, docType, content string
	if err := h.DB.QueryRow(r.Context(), `SELECT number, doc_type, xml FROM einvoices WHERE document_id=$1 AND tenant_id=$2`,
		id, httpx.Principal(r).TenantID).Scan(&number, &docType, &content); err != nil {
		h.Fail(w, r, err)
		return
	}
	name := "factura-" + number + ".xml"
	switch docType {
	case "credit_note":
		name = "nota-credito-" + number + ".xml"
	case "debit_note":
		name = "nota-debito-" + number + ".xml"
	}
	// JSON y no application/xml: los clientes solo hablan con la API a través
	// de @orbita/api-client, que maneja la sesión.
	httpx.JSON(w, http.StatusOK, map[string]string{"filename": name, "content": content})
}

// emitData es lo común a facturas y notas: el documento, el emisor, el
// adquirente y las líneas, leído dentro de la transacción.
type emitData struct {
	kind, status, notes, subtotal, tax, total, currency string
	issue                                               time.Time
	due                                                 *time.Time
	prof                                                *Profile
	buyer                                               Identification
	customer                                            Party
	lines                                               []Line
}

func supplierOf(prof *Profile) Party {
	return Party{Name: prof.LegalName, ID: Identification{Number: prof.NIT, DV: prof.DV, Type: "31"}, PersonType: prof.PersonType,
		TaxLevelCodes: prof.TaxLevelCodes, TaxScheme: prof.TaxScheme, Address: prof.Address, City: prof.City, CityCode: prof.CityCode,
		Department: prof.Department, DepartmentCode: prof.DepartmentCode, PostalCode: prof.PostalCode, Phone: prof.Phone, Email: prof.Email}
}

// emit convierte una factura de venta en factura electrónica, o una nota
// crédito en nota crédito electrónica. Es idempotente: si ya existe devuelve
// la misma, con el mismo número y CUFE o CUDE.
func (h *Handler) emit(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	// Solo las notas leen el cuerpo: el concepto de corrección, opcional.
	var req struct {
		Concept *int `json:"concept"`
	}
	if r.ContentLength > 0 {
		if err := httpx.Decode(r, &req); err != nil {
			h.Fail(w, r, err)
			return
		}
	}
	created := false
	var sub Submission
	err = pgx.BeginFunc(r.Context(), h.DB, func(tx pgx.Tx) error {
		var d emitData
		var contactID string
		err := tx.QueryRow(r.Context(), `SELECT kind, status, notes, contact_id, subtotal::text, tax_total::text, total::text, issue_date, due_date
			FROM documents WHERE id=$1 AND tenant_id=$2 FOR UPDATE`, id, p.TenantID).Scan(&d.kind, &d.status, &d.notes, &contactID,
			&d.subtotal, &d.tax, &d.total, &d.issue, &d.due)
		if err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM einvoices WHERE document_id=$1)`, id).Scan(&exists); err != nil || exists {
			return err
		}
		if err := checkEmittable(d.kind, d.status); err != nil {
			return err
		}
		// El perfil se bloquea: numera las notas crédito.
		d.prof, err = scanProfile(tx.QueryRow(r.Context(), `SELECT `+profileCols+` FROM einvoice_profiles WHERE tenant_id=$1 FOR UPDATE`, p.TenantID))
		if err != nil {
			return err
		}
		if d.prof == nil {
			return httpx.Errf(http.StatusConflict, "completa los datos fiscales de la empresa antes de emitir documentos electrónicos")
		}

		var c struct{ kind, name, taxID, email, phone, city, address string }
		if err := tx.QueryRow(r.Context(), `SELECT kind, name, tax_id, email, phone, city, address FROM contacts WHERE id=$1 AND tenant_id=$2`,
			contactID, p.TenantID).Scan(&c.kind, &c.name, &c.taxID, &c.email, &c.phone, &c.city, &c.address); err != nil {
			return err
		}
		if d.buyer, err = ParseTaxID(c.taxID, c.kind == "company"); err != nil {
			return err
		}
		d.customer = Party{Name: c.name, ID: d.buyer, PersonType: personType(c.kind), Address: c.address, City: c.city, Phone: c.phone, Email: c.email}

		rows, err := tx.Query(r.Context(), `SELECT l.description, COALESCE(pr.sku,''), l.qty::text, l.unit_price::text, l.discount_pct::text,
			round(l.qty * l.unit_price, 2)::text, l.line_subtotal::text, l.tax_rate::text, l.line_tax::text
			FROM document_lines l LEFT JOIN products pr ON pr.id=l.product_id WHERE l.document_id=$1 ORDER BY l.position`, id)
		if err != nil {
			return err
		}
		d.lines, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Line, error) {
			var l Line
			err := row.Scan(&l.Description, &l.SKU, &l.Qty, &l.UnitPrice, &l.DiscountPct, &l.Gross, &l.Subtotal, &l.TaxRate, &l.Tax)
			return l, err
		})
		if err != nil {
			return err
		}
		if err := tx.QueryRow(r.Context(), `SELECT currency FROM tenants WHERE id=$1`, p.TenantID).Scan(&d.currency); err != nil {
			return err
		}

		if d.kind == "credit_note" || d.kind == "debit_note" {
			sub, err = h.emitNote(r, tx, id, d, req.Concept)
		} else {
			sub, err = h.emitInvoice(r, tx, id, d)
		}
		created = err == nil
		return err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if created {
		// La transmisión va fuera de la transacción: el número y el CUFE ya
		// quedaron fijos y un fallo del proveedor se reintenta con /send.
		h.transmit(r.Context(), p.TenantID, id, sub)
	}
	e, err := h.load(r.Context(), h.DB, p.TenantID, id)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpx.JSON(w, status, e)
}

func (h *Handler) emitInvoice(r *http.Request, tx pgx.Tx, id string, d emitData) (Submission, error) {
	p := httpx.Principal(r)
	// La resolución activa se bloquea: dos facturas simultáneas nunca
	// reciben el mismo número, y la numeración no deja huecos.
	var res BillingResolution
	var from, to time.Time
	var sealed []byte
	var resID string
	err := tx.QueryRow(r.Context(), `SELECT id, resolution_number, prefix, from_number, to_number, next_number, valid_from, valid_to, technical_key
		FROM billing_resolutions WHERE tenant_id=$1 AND active FOR UPDATE`, p.TenantID).Scan(&resID, &res.ResolutionNumber, &res.Prefix,
		&res.FromNumber, &res.ToNumber, &res.NextNumber, &from, &to, &sealed)
	if errors.Is(err, pgx.ErrNoRows) {
		return Submission{}, httpx.Errf(http.StatusConflict, "registra una resolución de numeración de la DIAN antes de emitir facturas electrónicas")
	}
	if err != nil {
		return Submission{}, err
	}
	now := h.Now()
	if err := checkUsable(resolutionState(now.In(colombia), res.FromNumber, res.ToNumber, res.NextNumber, from, to)); err != nil {
		return Submission{}, err
	}
	key, err := h.box.Open(sealed, techKeyAAD(p.TenantID))
	if err != nil {
		// Pasa si cambió DATA_ENCRYPTION_KEY: la clave guardada ya no se puede leer.
		h.Log.Warn("technical key unreadable", "resolution", resID, "err", err)
		return Submission{}, httpx.Errf(http.StatusConflict, "no se pudo leer la clave técnica de la resolución; regístrala de nuevo")
	}

	prof := d.prof
	number := res.Prefix + strconv.FormatInt(res.NextNumber, 10)
	cufe := Cufe(CufeInput{Number: number, IssuedAt: now, Subtotal: d.subtotal, IVA: d.tax, Total: d.total,
		IssuerNIT: prof.NIT, BuyerID: d.buyer.Number, TechKey: string(key), Environment: prof.Environment})
	local := now.In(colombia)
	inv := Invoice{
		Number: number, CUFE: cufe, IssuedAt: local.Format(time.DateOnly), IssuedTime: local.Format("15:04:05-07:00"),
		Environment: prof.Environment, Currency: d.currency, Notes: d.notes, Lines: d.lines, Subtotal: d.subtotal, TaxTotal: d.tax,
		Total: d.total, QR: QRURL(prof.Environment, cufe),
		Resolution: Resolution{Number: res.ResolutionNumber, Prefix: res.Prefix, From: res.FromNumber, To: res.ToNumber,
			ValidFrom: from.Format(time.DateOnly), ValidTo: to.Format(time.DateOnly)},
		Supplier: supplierOf(prof), Customer: d.customer,
	}
	if d.due != nil && d.due.After(d.issue) {
		inv.Credit, inv.DueDate = true, d.due.Format(time.DateOnly)
	}
	doc, err := BuildXML(inv)
	if err != nil {
		return Submission{}, err
	}
	if _, err := tx.Exec(r.Context(), `UPDATE billing_resolutions SET next_number=next_number+1 WHERE id=$1`, resID); err != nil {
		return Submission{}, err
	}
	if _, err := tx.Exec(r.Context(), `INSERT INTO einvoices (tenant_id, document_id, resolution_id, number, cufe, environment, issued_at,
		provider, xml) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, p.TenantID, id, resID, number, cufe, prof.Environment, now,
		h.provider.Name(), string(doc)); err != nil {
		return Submission{}, err
	}
	h.Audit(r.Context(), tx, p, "emit", "einvoice", id, map[string]string{"number": number, "environment": prof.Environment})
	return Submission{TenantID: p.TenantID, IssuerNIT: prof.NIT, Number: number, CUFE: cufe, Environment: prof.Environment, XML: doc}, nil
}

// emitNote genera la nota electrónica de una nota crédito (CustomizationID 20)
// o débito (CustomizationID 30) cuya factura ya es factura electrónica.
func (h *Handler) emitNote(r *http.Request, tx pgx.Tx, id string, d emitData, requested *int) (Submission, error) {
	p := httpx.Principal(r)
	prof := d.prof
	debit := d.kind == "debit_note"
	var ref struct {
		id, number, cufe, env, total string
		issued                       time.Time
	}
	err := tx.QueryRow(r.Context(), `SELECT e.id, e.number, e.cufe, e.environment, e.issued_at, s.total::text
		FROM documents n
		JOIN documents s ON s.id=n.source_id AND s.tenant_id=n.tenant_id
		JOIN einvoices e ON e.document_id=s.id AND e.tenant_id=s.tenant_id AND e.doc_type='invoice'
		WHERE n.id=$1 AND n.tenant_id=$2`, id, p.TenantID).Scan(&ref.id, &ref.number, &ref.cufe, &ref.env, &ref.issued, &ref.total)
	if errors.Is(err, pgx.ErrNoRows) {
		return Submission{}, httpx.Errf(http.StatusConflict, "la factura de esta nota no es factura electrónica: emite primero la factura electrónica")
	}
	if err != nil {
		return Submission{}, err
	}
	if ref.env != prof.Environment {
		return Submission{}, httpx.Errf(http.StatusConflict, "la factura electrónica se emitió en otro ambiente (pruebas o producción) que el actual")
	}
	var concept int
	if debit {
		concept, err = debitConcept(requested)
	} else {
		concept, err = creditConcept(requested, d.total, ref.total)
	}
	if err != nil {
		return Submission{}, err
	}
	var sealed []byte
	if err := tx.QueryRow(r.Context(), `SELECT software_pin FROM einvoice_profiles WHERE tenant_id=$1`, p.TenantID).Scan(&sealed); err != nil {
		return Submission{}, err
	}
	if sealed == nil {
		return Submission{}, httpx.Errf(http.StatusConflict, "registra el PIN del software en los datos fiscales antes de emitir notas electrónicas")
	}
	pin, err := h.box.Open(sealed, softwarePINAAD(p.TenantID))
	if err != nil {
		h.Log.Warn("software pin unreadable", "err", err)
		return Submission{}, httpx.Errf(http.StatusConflict, "no se pudo leer el PIN del software; regístralo de nuevo")
	}

	now := h.Now()
	number := prof.CreditNotePrefix + strconv.FormatInt(prof.CreditNoteNext, 10)
	description := creditDescription(concept, d.notes)
	if debit {
		number = prof.DebitNotePrefix + strconv.FormatInt(prof.DebitNoteNext, 10)
		description = debitDescription(concept, d.notes)
	}
	cude := Cude(CufeInput{Number: number, IssuedAt: now, Subtotal: d.subtotal, IVA: d.tax, Total: d.total,
		IssuerNIT: prof.NIT, BuyerID: d.buyer.Number, Environment: prof.Environment}, string(pin))
	local := now.In(colombia)
	note := Note{
		Number: number, CUDE: cude, IssuedAt: local.Format(time.DateOnly), IssuedTime: local.Format("15:04:05-07:00"),
		Environment: prof.Environment, Currency: d.currency, Concept: concept, Description: description,
		Supplier: supplierOf(prof), Customer: d.customer, Lines: d.lines,
		Subtotal: d.subtotal, TaxTotal: d.tax, Total: d.total, QR: QRURL(prof.Environment, cude),
	}
	note.Invoice.Number, note.Invoice.CUFE, note.Invoice.IssuedAt = ref.number, ref.cufe, ref.issued.In(colombia).Format(time.DateOnly)
	build, counter := BuildCreditNoteXML, "credit_note_next"
	if debit {
		build, counter = BuildDebitNoteXML, "debit_note_next"
	}
	doc, err := build(note)
	if err != nil {
		return Submission{}, err
	}
	// counter es una de dos columnas fijas, nunca dato del cliente.
	if _, err := tx.Exec(r.Context(), `UPDATE einvoice_profiles SET `+counter+`=`+counter+`+1 WHERE tenant_id=$1`, p.TenantID); err != nil {
		return Submission{}, err
	}
	if _, err := tx.Exec(r.Context(), `INSERT INTO einvoices (tenant_id, document_id, doc_type, reference_id, discrepancy_code, number,
		cufe, environment, issued_at, provider, xml) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, p.TenantID, id, d.kind, ref.id,
		concept, number, cude, prof.Environment, now, h.provider.Name(), string(doc)); err != nil {
		return Submission{}, err
	}
	h.Audit(r.Context(), tx, p, "emit", "einvoice", id, map[string]any{"number": number, "environment": prof.Environment,
		"type": d.kind, "concept": concept})
	return Submission{TenantID: p.TenantID, IssuerNIT: prof.NIT, Number: number, CUFE: cude, Environment: prof.Environment, XML: doc}, nil
}

// transmit envía al proveedor y guarda la respuesta. Sin proveedor no hace nada.
func (h *Handler) transmit(ctx context.Context, tenantID, docID string, sub Submission) {
	if h.provider.Name() == "none" {
		return
	}
	rec, err := h.provider.Send(ctx, sub)
	if err != nil || !validReceipt(rec) {
		h.Log.Warn("einvoice send failed", "provider", h.provider.Name(), "document", docID, "err", err)
		_, _ = h.DB.Exec(ctx, `UPDATE einvoices SET message=$3, updated_at=now() WHERE document_id=$1 AND tenant_id=$2`,
			docID, tenantID, "no se pudo transmitir; reintenta el envío")
		return
	}
	_, err = h.DB.Exec(ctx, `UPDATE einvoices SET status=$3, provider_ref=$4, message=$5, updated_at=now() WHERE document_id=$1 AND tenant_id=$2`,
		docID, tenantID, rec.Status, httpx.Trim(rec.Reference, 200), httpx.Trim(rec.Message, 2000))
	if err != nil {
		h.Log.Error("einvoice status update", "document", docID, "err", err)
	}
}

// send reintenta la transmisión de una factura generada o rechazada.
func (h *Handler) send(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if h.provider.Name() == "none" {
		h.Fail(w, r, httpx.Errf(http.StatusConflict, "no hay proveedor tecnológico configurado; el XML queda listo para enviarlo"))
		return
	}
	var sub Submission
	var status, content string
	err = h.DB.QueryRow(r.Context(), `SELECT e.number, e.cufe, e.environment, e.status, e.xml, pr.nit FROM einvoices e
		JOIN einvoice_profiles pr ON pr.tenant_id=e.tenant_id WHERE e.document_id=$1 AND e.tenant_id=$2`, id, p.TenantID).
		Scan(&sub.Number, &sub.CUFE, &sub.Environment, &status, &content, &sub.IssuerNIT)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if status == StatusAccepted || status == StatusSent {
		h.Fail(w, r, httpx.Errf(http.StatusConflict, "la factura electrónica ya se transmitió"))
		return
	}
	sub.TenantID, sub.XML = p.TenantID, []byte(content)
	h.transmit(r.Context(), p.TenantID, id, sub)
	h.Audit(r.Context(), h.DB, p, "send", "einvoice", id, nil)
	e, err := h.load(r.Context(), h.DB, p.TenantID, id)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, e)
}

func personType(contactKind string) int {
	if contactKind == "company" {
		return 1
	}
	return 2
}
