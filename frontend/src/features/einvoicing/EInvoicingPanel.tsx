import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../lib/api'
import { date } from '../../lib/format'
import { nitCheckDigit } from '../../lib/nit'
import type { BillingResolution, BillingResolutionRequest, EInvoiceProfile, EInvoicingSettings } from '../../lib/types'
import { Empty, ErrorBox, Field, Modal, Skeleton, useToast } from '../../components/ui'
import { t } from '../../i18n'

const blankProfile: EInvoiceProfile = {
  nit: '', dv: '', legal_name: '', person_type: 1, tax_level_codes: 'R-99-PN', tax_scheme: '01', address: '', city: '',
  city_code: '', department: '', department_code: '', postal_code: '', phone: '', email: '', environment: 'test',
  credit_note_prefix: 'NC',
  debit_note_prefix: 'ND',
}

/** Ajustes → Facturación electrónica (solo owner y admin). */
export function EInvoicingPanel() {
  const { data, error, isLoading } = useQuery({ queryKey: ['einvoicing'], queryFn: () => api.get<EInvoicingSettings>('/einvoicing') })
  if (isLoading) return <div className="panel"><Skeleton /></div>
  if (error || !data) return <ErrorBox error={error} />
  return (
    <>
      <section className="panel panel-body stack" style={{ gap: 8 }}>
        <h2>{t('Facturación electrónica DIAN')}</h2>
        <p className="small muted">
          {t('Órbita genera el número de la resolución, el CUFE, el XML UBL 2.1 y el código QR de cada factura. La firma digital y el envío a la DIAN los hace un proveedor tecnológico autorizado.')}
        </p>
        <p className={`small ${data.provider_configured ? '' : 'text-warn'}`}>
          {data.provider_configured
            ? t('Proveedor tecnológico: {name}.', { name: data.provider })
            : t('Todavía no hay proveedor tecnológico configurado: las facturas quedan generadas, sin transmitir.')}
        </p>
      </section>
      <ProfileForm key={data.profile?.updated_at ?? 'new'} initial={data.profile ?? blankProfile} />
      <Resolutions list={data.resolutions} />
    </>
  )
}

function ProfileForm({ initial }: { initial: EInvoiceProfile & { software_pin_set?: boolean } }) {
  const qc = useQueryClient()
  const toast = useToast()
  const [p, setP] = useState<EInvoiceProfile>(initial)
  const set = <K extends keyof EInvoiceProfile>(k: K, v: EInvoiceProfile[K]) => setP((x) => ({ ...x, [k]: v }))
  const save = useMutation({
    mutationFn: () => api.put<EInvoicingSettings>('/einvoicing/profile', p),
    onSuccess: (s) => {
      qc.setQueryData(['einvoicing'], s)
      toast(t('Datos fiscales guardados'))
    },
  })
  const dv = nitCheckDigit(p.nit)
  function submit(e: FormEvent) {
    e.preventDefault()
    save.mutate()
  }
  return (
    <section className="panel">
      <div className="panel-head"><h2>{t('Datos fiscales del emisor')}</h2></div>
      <form className="panel-body form-grid" onSubmit={submit}>
        <div className="full"><ErrorBox error={save.error} /></div>
        <Field label={t('NIT (sin dígito de verificación)')}>
          <input className="input" inputMode="numeric" required value={p.nit} autoComplete="off"
            onChange={(e) => { const nit = e.target.value; setP((x) => ({ ...x, nit, dv: nitCheckDigit(nit) ?? x.dv })) }} />
        </Field>
        <Field label={t('Dígito de verificación')} hint={dv && dv !== p.dv ? t('Según el NIT debería ser {dv}', { dv }) : undefined}>
          <input className="input" inputMode="numeric" required maxLength={1} value={p.dv} onChange={(e) => set('dv', e.target.value)} />
        </Field>
        <Field label={t('Razón social')}>
          <input className="input" required value={p.legal_name} onChange={(e) => set('legal_name', e.target.value)} />
        </Field>
        <Field label={t('Tipo de persona')}>
          <select className="input" value={p.person_type} onChange={(e) => set('person_type', Number(e.target.value) as 1 | 2)}>
            <option value={1}>{t('Jurídica')}</option>
            <option value={2}>{t('Natural')}</option>
          </select>
        </Field>
        <Field label={t('Responsabilidades fiscales')} hint={t('Como en la casilla 53 del RUT, separadas por punto y coma: O-13;O-15. Si no tiene, R-99-PN.')}>
          <input className="input mono" value={p.tax_level_codes} onChange={(e) => set('tax_level_codes', e.target.value.toUpperCase())} />
        </Field>
        <Field label={t('Tributo')}>
          <select className="input" value={p.tax_scheme} onChange={(e) => set('tax_scheme', e.target.value as '01' | 'ZZ')}>
            <option value="01">{t('01: IVA')}</option>
            <option value="ZZ">{t('ZZ: no aplica')}</option>
          </select>
        </Field>
        <Field label={t('Dirección')}>
          <input className="input" required value={p.address} onChange={(e) => set('address', e.target.value)} />
        </Field>
        <Field label={t('Municipio')}>
          <input className="input" required value={p.city} onChange={(e) => set('city', e.target.value)} />
        </Field>
        <Field label={t('Código DANE del municipio')} hint={t('5 dígitos; Medellín es 05001 y Bogotá 11001.')}>
          <input className="input" inputMode="numeric" required maxLength={5} value={p.city_code} onChange={(e) => set('city_code', e.target.value)} />
        </Field>
        <Field label={t('Departamento')}>
          <input className="input" required value={p.department} onChange={(e) => set('department', e.target.value)} />
        </Field>
        <Field label={t('Código DANE del departamento')}>
          <input className="input" inputMode="numeric" required maxLength={2} value={p.department_code} onChange={(e) => set('department_code', e.target.value)} />
        </Field>
        <Field label={t('Código postal')}>
          <input className="input" inputMode="numeric" value={p.postal_code} onChange={(e) => set('postal_code', e.target.value)} />
        </Field>
        <Field label={t('Teléfono')}>
          <input className="input" type="tel" value={p.phone} onChange={(e) => set('phone', e.target.value)} />
        </Field>
        <Field label={t('Correo de facturación')}>
          <input className="input" type="email" required value={p.email} onChange={(e) => set('email', e.target.value)} />
        </Field>
        <Field label={t('Prefijo de las notas crédito')} hint={t('Hasta 4 caracteres. Las notas crédito electrónicas no usan resolución de numeración.')}>
          <input className="input mono" maxLength={4} value={p.credit_note_prefix ?? ''}
            onChange={(e) => set('credit_note_prefix', e.target.value.toUpperCase())} />
        </Field>
        <Field label={t('Prefijo de las notas débito')} hint={t('Hasta 4 caracteres, con su propio consecutivo.')}>
          <input className="input mono" maxLength={4} value={p.debit_note_prefix ?? ''}
            onChange={(e) => set('debit_note_prefix', e.target.value.toUpperCase())} />
        </Field>
        <Field label={t('PIN del software')}
          hint={initial.software_pin_set
            ? t('Ya está registrado. Escribe uno solo si cambió; se guarda cifrado y no se vuelve a mostrar.')
            : t('Lo da tu proveedor tecnológico o el registro del software en la DIAN. Se usa en el CUDE de las notas crédito y débito; se guarda cifrado.')}>
          <input className="input mono" type="password" autoComplete="off" value={p.software_pin ?? ''}
            placeholder={initial.software_pin_set ? '••••••' : ''} onChange={(e) => set('software_pin', e.target.value)} />
        </Field>
        <fieldset className="full fieldset">
          <legend>{t('Ambiente')}</legend>
          <label className="check">
            <input type="radio" name="env" checked={p.environment === 'test'} onChange={() => set('environment', 'test')} />
            <span>{t('Pruebas (habilitación): las facturas no tienen validez fiscal')}</span>
          </label>
          <label className="check">
            <input type="radio" name="env" checked={p.environment === 'production'} onChange={() => set('environment', 'production')} />
            <span>{t('Producción: solo cuando la DIAN te haya habilitado')}</span>
          </label>
        </fieldset>
        <div className="full"><button className="btn primary" disabled={save.isPending}>{t('Guardar')}</button></div>
      </form>
    </section>
  )
}

function stateLabel(r: BillingResolution): { text: string; tone: string } | null {
  const s = r.state
  if (s.exhausted) return { text: t('Agotada'), tone: 'red' }
  if (s.expired) return { text: t('Vencida'), tone: 'red' }
  if (s.not_yet_valid) return { text: t('Aún no vigente'), tone: 'amber' }
  if (s.running_low) return { text: t('Quedan {n} números', { n: s.remaining }), tone: 'amber' }
  if (s.expiring_soon) return { text: t('Vence pronto'), tone: 'amber' }
  return null
}

function Resolutions({ list }: { list: BillingResolution[] }) {
  const qc = useQueryClient()
  const toast = useToast()
  const [adding, setAdding] = useState(false)
  const toggle = useMutation({
    mutationFn: (r: BillingResolution) => api.patch<EInvoicingSettings>(`/einvoicing/resolutions/${r.id}`, { active: !r.active }),
    onSuccess: (s) => {
      qc.setQueryData(['einvoicing'], s)
      toast(t('Resolución actualizada'))
    },
    onError: (e) => toast(e.message, 'error'),
  })
  return (
    <section className="panel">
      <div className="panel-head">
        <h2>{t('Resoluciones de numeración')}</h2>
        <button className="btn small" onClick={() => setAdding(true)}>{t('Registrar resolución')}</button>
      </div>
      {list.length === 0 ? (
        <Empty title={t('Sin resoluciones')}>{t('Registra la que te dio la DIAN en el portal de numeración, con su clave técnica.')}</Empty>
      ) : (
        <div className="table-wrap" style={{ border: 0 }}>
          <table>
            <thead>
              <tr>
                <th>{t('Resolución')}</th>
                <th>{t('Rango')}</th>
                <th>{t('Siguiente')}</th>
                <th>{t('Vigencia')}</th>
                <th>{t('Estado')}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {list.map((r) => {
                const st = stateLabel(r)
                return (
                  <tr key={r.id}>
                    <td className="mono">{r.resolution_number}</td>
                    <td className="mono">{r.prefix}{r.from_number} –<br />{r.prefix}{r.to_number}</td>
                    <td className="mono">{r.state.exhausted ? '—' : `${r.prefix}${r.next_number}`}</td>
                    <td>{date(r.valid_from)} –<br />{date(r.valid_to)}</td>
                    <td>
                      <span className={`badge ${r.active ? 'green' : ''}`}>{r.active ? t('Activa') : t('Inactiva')}</span>{' '}
                      {st && <span className={`badge ${st.tone}`}>{st.text}</span>}
                    </td>
                    <td className="right">
                      <button className="btn ghost small" disabled={toggle.isPending} onClick={() => toggle.mutate(r)}>
                        {r.active ? t('Desactivar') : t('Activar')}
                      </button>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}
      {adding && <ResolutionForm onClose={() => setAdding(false)} />}
    </section>
  )
}

function ResolutionForm({ onClose }: { onClose: () => void }) {
  const qc = useQueryClient()
  const toast = useToast()
  const [r, setR] = useState<BillingResolutionRequest>({
    resolution_number: '', prefix: '', from_number: 1, to_number: 1000, valid_from: '', valid_to: '', technical_key: '', active: true,
  })
  const [next, setNext] = useState('')
  const set = <K extends keyof BillingResolutionRequest>(k: K, v: BillingResolutionRequest[K]) => setR((x) => ({ ...x, [k]: v }))
  const save = useMutation({
    mutationFn: () => api.post<EInvoicingSettings>('/einvoicing/resolutions', { ...r, next_number: next ? Number(next) : undefined }),
    onSuccess: (s) => {
      qc.setQueryData(['einvoicing'], s)
      toast(t('Resolución registrada y activa'))
      onClose()
    },
  })
  return (
    <Modal
      open
      onClose={onClose}
      title={t('Registrar resolución de numeración')}
      footer={
        <>
          <button className="btn" onClick={onClose}>{t('Cancelar')}</button>
          <button className="btn primary" disabled={save.isPending} onClick={() => save.mutate()}>{t('Guardar')}</button>
        </>
      }
    >
      <div className="form-grid">
        <div className="full"><ErrorBox error={save.error} /></div>
        <Field label={t('Número de resolución')}>
          <input className="input mono" inputMode="numeric" value={r.resolution_number} onChange={(e) => set('resolution_number', e.target.value)} />
        </Field>
        <Field label={t('Prefijo')} hint={t('Hasta 4 caracteres; vacío si la resolución no tiene.')}>
          <input className="input mono" maxLength={4} value={r.prefix} onChange={(e) => set('prefix', e.target.value.toUpperCase())} />
        </Field>
        <Field label={t('Desde el número')}>
          <input className="input" type="number" min={1} value={r.from_number} onChange={(e) => set('from_number', Number(e.target.value))} />
        </Field>
        <Field label={t('Hasta el número')}>
          <input className="input" type="number" min={1} value={r.to_number} onChange={(e) => set('to_number', Number(e.target.value))} />
        </Field>
        <Field label={t('Vigente desde')}>
          <input className="input" type="date" value={r.valid_from} onChange={(e) => set('valid_from', e.target.value)} />
        </Field>
        <Field label={t('Vigente hasta')}>
          <input className="input" type="date" value={r.valid_to} onChange={(e) => set('valid_to', e.target.value)} />
        </Field>
        <Field label={t('Clave técnica')} hint={t('Se guarda cifrada y no se vuelve a mostrar.')}>
          <input className="input mono" autoComplete="off" spellCheck={false} value={r.technical_key} onChange={(e) => set('technical_key', e.target.value)} />
        </Field>
        <Field label={t('Siguiente número (opcional)')} hint={t('Solo si vienes de otro sistema y ya usaste parte del rango.')}>
          <input className="input" type="number" min={1} value={next} onChange={(e) => setNext(e.target.value)} />
        </Field>
      </div>
    </Modal>
  )
}
