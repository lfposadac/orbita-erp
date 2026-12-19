package crm

import (
	"net/http"
	"orbita/internal/platform/httpx"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ---------- contactos ----------

type Contact struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	Phone       string    `json:"phone"`
	TaxID       string    `json:"tax_id"`
	CompanyID   *string   `json:"company_id"`
	CompanyName string    `json:"company_name"`
	City        string    `json:"city"`
	Address     string    `json:"address"`
	Source      string    `json:"source"`
	Tags        []string  `json:"tags"`
	Notes       string    `json:"notes"`
	OwnerID     *string   `json:"owner_id"`
	OwnerName   string    `json:"owner_name"`
	CreatedAt   time.Time `json:"created_at"`
}

const contactCols = `c.id, c.kind, c.name, c.email, c.phone, c.tax_id, c.company_id, COALESCE(co.name,''),
	c.city, c.address, c.source, c.tags, c.notes, c.owner_id, COALESCE(u.name,''), c.created_at`

const contactFrom = ` FROM contacts c LEFT JOIN contacts co ON co.id=c.company_id LEFT JOIN users u ON u.id=c.owner_id `

func scanContact(row pgx.Row) (Contact, error) {
	var c Contact
	err := row.Scan(&c.ID, &c.Kind, &c.Name, &c.Email, &c.Phone, &c.TaxID, &c.CompanyID, &c.CompanyName,
		&c.City, &c.Address, &c.Source, &c.Tags, &c.Notes, &c.OwnerID, &c.OwnerName, &c.CreatedAt)
	return c, err
}

func (h *Handler) listContacts(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	limit, offset := httpx.Paging(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	kind := r.URL.Query().Get("kind")
	rows, err := h.DB.Query(r.Context(), `SELECT `+contactCols+contactFrom+`
		WHERE c.tenant_id=$1
		  AND ($2='' OR c.name ILIKE '%'||$2||'%' OR c.email ILIKE '%'||$2||'%' OR c.tax_id ILIKE '%'||$2||'%' OR c.city ILIKE '%'||$2||'%')
		  AND ($3='' OR c.kind=$3)
		ORDER BY c.name LIMIT $4 OFFSET $5`, p.TenantID, q, kind, limit, offset)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Contact, error) { return scanContact(row) })
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

type contactReq struct {
	Kind      string   `json:"kind"`
	Name      string   `json:"name"`
	Email     string   `json:"email"`
	Phone     string   `json:"phone"`
	TaxID     string   `json:"tax_id"`
	CompanyID *string  `json:"company_id"`
	City      string   `json:"city"`
	Address   string   `json:"address"`
	Source    string   `json:"source"`
	Tags      []string `json:"tags"`
	Notes     string   `json:"notes"`
	OwnerID   *string  `json:"owner_id"`
}

func (h *Handler) validateContact(r *http.Request, c *contactReq) error {
	p := httpx.Principal(r)
	c.Name = httpx.Trim(c.Name, 200)
	c.Email = strings.ToLower(httpx.Trim(c.Email, 254))
	c.Phone, c.TaxID, c.City = httpx.Trim(c.Phone, 40), httpx.Trim(c.TaxID, 40), httpx.Trim(c.City, 80)
	c.Address, c.Source, c.Notes = httpx.Trim(c.Address, 300), httpx.Trim(c.Source, 60), httpx.Trim(c.Notes, 5000)
	if c.Kind != "company" && c.Kind != "person" {
		return httpx.Errf(http.StatusBadRequest, "tipo debe ser company o person")
	}
	if c.Name == "" {
		return httpx.Errf(http.StatusBadRequest, "el nombre es obligatorio")
	}
	if c.Email != "" && !httpx.ValidEmail(c.Email) {
		return httpx.Errf(http.StatusBadRequest, "email inválido")
	}
	tags := []string{}
	for _, t := range c.Tags {
		if t = httpx.Trim(t, 40); t != "" && len(tags) < 20 {
			tags = append(tags, t)
		}
	}
	c.Tags = tags
	if c.OwnerID == nil || *c.OwnerID == "" {
		c.OwnerID = &p.UserID
	}
	if err := httpx.EnsureOwned(r.Context(), h.DB, p.TenantID, "users", c.OwnerID, "responsable"); err != nil {
		return err
	}
	return httpx.EnsureOwned(r.Context(), h.DB, p.TenantID, "contacts", c.CompanyID, "empresa")
}

func (h *Handler) getContact(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	c, err := scanContact(h.DB.QueryRow(r.Context(), `SELECT `+contactCols+contactFrom+` WHERE c.id=$1 AND c.tenant_id=$2`, id, p.TenantID))
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, c)
}

func (h *Handler) createContact(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	var req contactReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := h.validateContact(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	var id string
	err := h.DB.QueryRow(r.Context(), `INSERT INTO contacts(tenant_id,kind,name,email,phone,tax_id,company_id,city,address,source,tags,notes,owner_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING id`,
		p.TenantID, req.Kind, req.Name, req.Email, req.Phone, req.TaxID, httpx.Nullable(req.CompanyID), req.City, req.Address,
		req.Source, req.Tags, req.Notes, httpx.Nullable(req.OwnerID)).Scan(&id)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	h.Audit(r.Context(), h.DB, p, "create", "contact", id, nil) // sin nombre: la bitácora es inmutable y no debe retener datos personales
	c, err := scanContact(h.DB.QueryRow(r.Context(), `SELECT `+contactCols+contactFrom+` WHERE c.id=$1`, id))
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, c)
}

func (h *Handler) updateContact(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req contactReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := h.validateContact(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if req.CompanyID != nil && *req.CompanyID == id {
		httpx.Error(w, http.StatusBadRequest, "un contacto no puede ser su propia empresa")
		return
	}
	tag, err := h.DB.Exec(r.Context(), `UPDATE contacts SET kind=$3,name=$4,email=$5,phone=$6,tax_id=$7,company_id=$8,city=$9,
		address=$10,source=$11,tags=$12,notes=$13,owner_id=$14,updated_at=now() WHERE id=$1 AND tenant_id=$2`,
		id, p.TenantID, req.Kind, req.Name, req.Email, req.Phone, req.TaxID, httpx.Nullable(req.CompanyID), req.City,
		req.Address, req.Source, req.Tags, req.Notes, httpx.Nullable(req.OwnerID))
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "no encontrado")
		return
	}
	h.Audit(r.Context(), h.DB, p, "update", "contact", id, nil)
	h.getContact(w, r)
}

func (h *Handler) deleteContact(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	tag, err := h.DB.Exec(r.Context(), `DELETE FROM contacts WHERE id=$1 AND tenant_id=$2`, id, p.TenantID)
	if err != nil {
		// 23503: tiene documentos de venta asociados
		h.Fail(w, r, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "no encontrado")
		return
	}
	h.Audit(r.Context(), h.DB, p, "delete", "contact", id, nil)
	w.WriteHeader(http.StatusNoContent)
}

// ---------- pipeline ----------

type Stage struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Position    int    `json:"position"`
	Probability int    `json:"probability"`
	IsWon       bool   `json:"is_won"`
	IsLost      bool   `json:"is_lost"`
}

func (h *Handler) listStages(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	rows, err := h.DB.Query(r.Context(), `SELECT id,name,position,probability,is_won,is_lost FROM pipeline_stages WHERE tenant_id=$1 ORDER BY position`, p.TenantID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Stage, error) {
		var st Stage
		err := row.Scan(&st.ID, &st.Name, &st.Position, &st.Probability, &st.IsWon, &st.IsLost)
		return st, err
	})
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

type Deal struct {
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	ContactID     *string    `json:"contact_id"`
	ContactName   string     `json:"contact_name"`
	StageID       string     `json:"stage_id"`
	Value         float64    `json:"value"`
	ExpectedClose *time.Time `json:"expected_close"`
	OwnerID       *string    `json:"owner_id"`
	OwnerName     string     `json:"owner_name"`
	ClosedAt      *time.Time `json:"closed_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

const dealSelect = `SELECT d.id, d.title, d.contact_id, COALESCE(c.name,''), d.stage_id, d.value::float8, d.expected_close,
	d.owner_id, COALESCE(u.name,''), d.closed_at, d.created_at
	FROM deals d LEFT JOIN contacts c ON c.id=d.contact_id LEFT JOIN users u ON u.id=d.owner_id `

func scanDeal(row pgx.Row) (Deal, error) {
	var d Deal
	err := row.Scan(&d.ID, &d.Title, &d.ContactID, &d.ContactName, &d.StageID, &d.Value, &d.ExpectedClose,
		&d.OwnerID, &d.OwnerName, &d.ClosedAt, &d.CreatedAt)
	return d, err
}

func (h *Handler) listDeals(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	contact := r.URL.Query().Get("contact_id")
	if contact != "" && !httpx.ValidUUID(contact) {
		httpx.JSON(w, http.StatusOK, []Deal{})
		return
	}
	rows, err := h.DB.Query(r.Context(), dealSelect+`WHERE d.tenant_id=$1 AND ($2='' OR d.contact_id::text=$2) ORDER BY d.updated_at DESC LIMIT 500`,
		p.TenantID, contact)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Deal, error) { return scanDeal(row) })
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

type dealReq struct {
	Title         string  `json:"title"`
	ContactID     *string `json:"contact_id"`
	StageID       string  `json:"stage_id"`
	Value         float64 `json:"value"`
	ExpectedClose *string `json:"expected_close"`
	OwnerID       *string `json:"owner_id"`
}

func (h *Handler) validateDeal(r *http.Request, d *dealReq) error {
	p := httpx.Principal(r)
	d.Title = httpx.Trim(d.Title, 200)
	if d.Title == "" {
		return httpx.Errf(http.StatusBadRequest, "el título es obligatorio")
	}
	if d.Value < 0 || d.Value > 1e12 {
		return httpx.Errf(http.StatusBadRequest, "valor inválido")
	}
	if d.ExpectedClose != nil && *d.ExpectedClose != "" {
		if _, err := time.Parse("2006-01-02", *d.ExpectedClose); err != nil {
			return httpx.Errf(http.StatusBadRequest, "fecha de cierre inválida (AAAA-MM-DD)")
		}
	}
	if d.OwnerID == nil || *d.OwnerID == "" {
		d.OwnerID = &p.UserID
	}
	if err := httpx.EnsureOwned(r.Context(), h.DB, p.TenantID, "pipeline_stages", &d.StageID, "etapa"); err != nil {
		return err
	}
	if d.StageID == "" {
		return httpx.Errf(http.StatusBadRequest, "la etapa es obligatoria")
	}
	if err := httpx.EnsureOwned(r.Context(), h.DB, p.TenantID, "contacts", d.ContactID, "contacto"); err != nil {
		return err
	}
	return httpx.EnsureOwned(r.Context(), h.DB, p.TenantID, "users", d.OwnerID, "responsable")
}

func (h *Handler) createDeal(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	var req dealReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := h.validateDeal(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	var id string
	err := h.DB.QueryRow(r.Context(), `INSERT INTO deals(tenant_id,title,contact_id,stage_id,value,expected_close,owner_id,closed_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,
		  CASE WHEN (SELECT is_won OR is_lost FROM pipeline_stages WHERE id=$4) THEN now() END) RETURNING id`,
		p.TenantID, req.Title, httpx.Nullable(req.ContactID), req.StageID, req.Value, httpx.Nullable(req.ExpectedClose), httpx.Nullable(req.OwnerID)).Scan(&id)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	h.Audit(r.Context(), h.DB, p, "create", "deal", id, map[string]any{"title": req.Title, "value": req.Value})
	d, err := scanDeal(h.DB.QueryRow(r.Context(), dealSelect+`WHERE d.id=$1`, id))
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, d)
}

func (h *Handler) updateDeal(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req dealReq
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := h.validateDeal(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	d, err := scanDeal(h.DB.QueryRow(r.Context(), `WITH upd AS (
		UPDATE deals SET title=$3, contact_id=$4, stage_id=$5, value=$6, expected_close=$7, owner_id=$8, updated_at=now(),
		  closed_at = CASE WHEN (SELECT is_won OR is_lost FROM pipeline_stages WHERE id=$5) THEN COALESCE(closed_at, now()) END
		WHERE id=$1 AND tenant_id=$2 RETURNING *)
		SELECT d.id, d.title, d.contact_id, COALESCE(c.name,''), d.stage_id, d.value::float8, d.expected_close,
		  d.owner_id, COALESCE(u.name,''), d.closed_at, d.created_at
		FROM upd d LEFT JOIN contacts c ON c.id=d.contact_id LEFT JOIN users u ON u.id=d.owner_id`,
		id, p.TenantID, req.Title, httpx.Nullable(req.ContactID), req.StageID, req.Value, httpx.Nullable(req.ExpectedClose), httpx.Nullable(req.OwnerID)))
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	h.Audit(r.Context(), h.DB, p, "update", "deal", id, map[string]any{"title": req.Title, "value": req.Value})
	httpx.JSON(w, http.StatusOK, d)
}

func (h *Handler) moveDeal(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req struct {
		StageID string `json:"stage_id"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := httpx.EnsureOwned(r.Context(), h.DB, p.TenantID, "pipeline_stages", &req.StageID, "etapa"); err != nil || req.StageID == "" {
		if err == nil {
			err = httpx.Errf(http.StatusBadRequest, "la etapa es obligatoria")
		}
		h.Fail(w, r, err)
		return
	}
	tag, err := h.DB.Exec(r.Context(), `UPDATE deals SET stage_id=$3, updated_at=now(),
		closed_at = CASE WHEN (SELECT is_won OR is_lost FROM pipeline_stages WHERE id=$3) THEN COALESCE(closed_at, now()) END
		WHERE id=$1 AND tenant_id=$2`, id, p.TenantID, req.StageID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "no encontrado")
		return
	}
	h.Audit(r.Context(), h.DB, p, "move", "deal", id, req)
	d, err := scanDeal(h.DB.QueryRow(r.Context(), dealSelect+`WHERE d.id=$1`, id))
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

func (h *Handler) deleteDeal(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	tag, err := h.DB.Exec(r.Context(), `DELETE FROM deals WHERE id=$1 AND tenant_id=$2`, id, p.TenantID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "no encontrado")
		return
	}
	h.Audit(r.Context(), h.DB, p, "delete", "deal", id, nil)
	w.WriteHeader(http.StatusNoContent)
}

// ---------- actividades ----------

type Activity struct {
	ID          string     `json:"id"`
	Kind        string     `json:"kind"`
	Subject     string     `json:"subject"`
	Body        string     `json:"body"`
	DueAt       *time.Time `json:"due_at"`
	Done        bool       `json:"done"`
	ContactID   *string    `json:"contact_id"`
	ContactName string     `json:"contact_name"`
	DealID      *string    `json:"deal_id"`
	DealTitle   string     `json:"deal_title"`
	OwnerName   string     `json:"owner_name"`
	CreatedAt   time.Time  `json:"created_at"`
}

const ActivitySelect = `SELECT a.id, a.kind, a.subject, a.body, a.due_at, a.done, a.contact_id, COALESCE(c.name,''),
	a.deal_id, COALESCE(d.title,''), COALESCE(u.name,''), a.created_at
	FROM activities a LEFT JOIN contacts c ON c.id=a.contact_id LEFT JOIN deals d ON d.id=a.deal_id
	LEFT JOIN users u ON u.id=a.owner_id `

func ScanActivity(row pgx.Row) (Activity, error) {
	var a Activity
	err := row.Scan(&a.ID, &a.Kind, &a.Subject, &a.Body, &a.DueAt, &a.Done, &a.ContactID, &a.ContactName,
		&a.DealID, &a.DealTitle, &a.OwnerName, &a.CreatedAt)
	return a, err
}

func (h *Handler) listActivities(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	q := r.URL.Query()
	contact, deal, status := q.Get("contact_id"), q.Get("deal_id"), q.Get("status")
	if (contact != "" && !httpx.ValidUUID(contact)) || (deal != "" && !httpx.ValidUUID(deal)) {
		httpx.JSON(w, http.StatusOK, []Activity{})
		return
	}
	limit, offset := httpx.Paging(r)
	rows, err := h.DB.Query(r.Context(), ActivitySelect+`
		WHERE a.tenant_id=$1 AND ($2='' OR a.contact_id::text=$2) AND ($3='' OR a.deal_id::text=$3)
		  AND ($4='' OR ($4='open' AND NOT a.done) OR ($4='done' AND a.done))
		ORDER BY a.done, a.due_at NULLS LAST, a.created_at DESC LIMIT $5 OFFSET $6`,
		p.TenantID, contact, deal, status, limit, offset)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Activity, error) { return ScanActivity(row) })
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) createActivity(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	var req struct {
		Kind      string     `json:"kind"`
		Subject   string     `json:"subject"`
		Body      string     `json:"body"`
		DueAt     *time.Time `json:"due_at"`
		ContactID *string    `json:"contact_id"`
		DealID    *string    `json:"deal_id"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	req.Subject, req.Body = httpx.Trim(req.Subject, 200), httpx.Trim(req.Body, 5000)
	switch req.Kind {
	case "call", "meeting", "task", "note", "email":
	default:
		httpx.Error(w, http.StatusBadRequest, "tipo de actividad inválido")
		return
	}
	if req.Subject == "" {
		httpx.Error(w, http.StatusBadRequest, "el asunto es obligatorio")
		return
	}
	if err := httpx.EnsureOwned(r.Context(), h.DB, p.TenantID, "contacts", req.ContactID, "contacto"); err != nil {
		h.Fail(w, r, err)
		return
	}
	if err := httpx.EnsureOwned(r.Context(), h.DB, p.TenantID, "deals", req.DealID, "negocio"); err != nil {
		h.Fail(w, r, err)
		return
	}
	var id string
	err := h.DB.QueryRow(r.Context(), `INSERT INTO activities(tenant_id,kind,subject,body,due_at,done,contact_id,deal_id,owner_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`,
		p.TenantID, req.Kind, req.Subject, req.Body, req.DueAt, req.Kind == "note", httpx.Nullable(req.ContactID), httpx.Nullable(req.DealID), p.UserID).Scan(&id)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	a, err := ScanActivity(h.DB.QueryRow(r.Context(), ActivitySelect+`WHERE a.id=$1`, id))
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, a)
}

func (h *Handler) toggleActivity(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	var req struct {
		Done bool `json:"done"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		h.Fail(w, r, err)
		return
	}
	tag, err := h.DB.Exec(r.Context(), `UPDATE activities SET done=$3 WHERE id=$1 AND tenant_id=$2`, id, p.TenantID, req.Done)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "no encontrado")
		return
	}
	a, err := ScanActivity(h.DB.QueryRow(r.Context(), ActivitySelect+`WHERE a.id=$1`, id))
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, a)
}

func (h *Handler) deleteActivity(w http.ResponseWriter, r *http.Request) {
	p := httpx.Principal(r)
	id, err := httpx.PathID(r)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	tag, err := h.DB.Exec(r.Context(), `DELETE FROM activities WHERE id=$1 AND tenant_id=$2`, id, p.TenantID)
	if err != nil {
		h.Fail(w, r, err)
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "no encontrado")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
