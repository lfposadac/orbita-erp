import { useState } from 'react'
import { Link } from 'react-router'
import { useMutation } from '@tanstack/react-query'
import { api, downloadJSON } from '../../lib/api'
import { useAuth } from '../../lib/auth'
import { clearPreferences, optionalCategories, storedItems } from '../../lib/storage'
import { legalDocs } from '../../legal/docs'
import { LEGAL_VERSION } from '../../legal/version'
import { ErrorBox, Field, Modal, useToast } from '../../components/ui'
import { t } from '../../i18n'

/** Derechos sobre los datos (Ajustes > Privacidad): acceso, portabilidad, supresión y almacenamiento. */
export function PrivacyPanel() {
  const { me } = useAuth()
  const toast = useToast()
  const [deleting, setDeleting] = useState(false)
  const exportMine = useMutation({
    mutationFn: () => downloadJSON('/me/export', 'orbita-mis-datos.json'),
    onError: (e) => toast(e.message, 'error'),
  })
  const exportCompany = useMutation({
    mutationFn: () => downloadJSON('/tenant/export', 'orbita-empresa.json'),
    onError: (e) => toast(e.message, 'error'),
  })
  const owner = me?.role === 'owner'

  return (
    <>
      <section className="panel">
        <div className="panel-head">
          <h2>{t('Tus datos')}</h2>
        </div>
        <div className="panel-body stack">
          <p className="muted">{t('Descarga en un archivo todo lo que Órbita guarda sobre ti: perfil, consentimientos, sesiones y actividad. Es gratis y puedes hacerlo cuando quieras.')}</p>
          <div className="row">
            <button className="btn" onClick={() => exportMine.mutate()} disabled={exportMine.isPending}>
              {exportMine.isPending ? t('Preparando…') : t('Descargar mis datos')}
            </button>
          </div>
          <p className="small muted">
            {t('Para corregir o eliminar tu usuario, pídeselo al administrador de tu empresa o escribe a la dirección de la')} <Link to="/legal/privacidad">{t('política de privacidad')}</Link>.
          </p>
        </div>
      </section>

      {owner && (
        <section className="panel">
          <div className="panel-head">
            <h2>{t('Datos de la empresa')}</h2>
          </div>
          <div className="panel-body stack">
            <p className="muted">{t('Descarga todos los datos de {company} en JSON: contactos, negocios, productos, documentos, pagos y bitácora. Sirve para llevártelos a otro sistema.', { company: me.company })}</p>
            <div className="row">
              <button className="btn" onClick={() => exportCompany.mutate()} disabled={exportCompany.isPending}>
                {exportCompany.isPending ? t('Preparando…') : t('Descargar datos de la empresa')}
              </button>
            </div>
            <div className="danger-zone stack">
              <h3>{t('Eliminar la empresa')}</h3>
              <p className="muted">{t('Borra la empresa, sus usuarios y todos sus datos de forma inmediata e irreversible. Descarga primero lo que quieras conservar.')}</p>
              <div className="row">
                <button className="btn danger" onClick={() => setDeleting(true)}>
                  {t('Eliminar la empresa…')}
                </button>
              </div>
            </div>
          </div>
        </section>
      )}

      <section className="panel">
        <div className="panel-head">
          <h2>{t('Almacenamiento en este navegador')}</h2>
        </div>
        <div className="panel-body stack">
          <p className="muted">
            {optionalCategories.length === 0
              ? t('Órbita no usa cookies, analítica ni publicidad. Solo guarda lo necesario para funcionar:')
              : t('Lo necesario para funcionar, más lo que aceptaste:')}
          </p>
          <ul className="panel-list">
            {storedItems.map((i) => (
              <li key={i.key}>
                <code className="mono" translate="no">{i.key}</code>
                <span className="muted small">{i.purpose()}</span>
              </li>
            ))}
          </ul>
          <div className="row">
            <button
              className="btn"
              onClick={() => {
                clearPreferences()
                toast(t('Preferencias borradas de este navegador'))
              }}
            >
              {t('Borrar mis preferencias')}
            </button>
          </div>
        </div>
      </section>

      <section className="panel">
        <div className="panel-head">
          <h2>{t('Documentos legales')}</h2>
          <span className="small muted">{t('Versión {v}', { v: LEGAL_VERSION })}</span>
        </div>
        <ul className="panel-list">
          {legalDocs().map((d) => (
            <li key={d.slug}>
              <Link to={`/legal/${d.slug}`}>{d.title}</Link>
            </li>
          ))}
        </ul>
      </section>
      {deleting && <DeleteCompany onClose={() => setDeleting(false)} />}
    </>
  )
}

function DeleteCompany({ onClose }: { onClose: () => void }) {
  const { me, logout } = useAuth()
  const [confirm, setConfirm] = useState('')
  const [password, setPassword] = useState('')
  const matches = confirm.trim().toLowerCase() === (me?.company ?? '').trim().toLowerCase()
  const del = useMutation({
    mutationFn: () => api.del('/tenant', { password, confirm }),
    onSuccess: () => logout(t('La empresa y todos sus datos fueron eliminados.')),
  })
  return (
    <Modal
      open
      onClose={onClose}
      title={t('Eliminar la empresa')}
      footer={
        <>
          <button className="btn" onClick={onClose}>
            {t('Cancelar')}
          </button>
          <button className="btn danger" form="delete-company" disabled={!matches || del.isPending}>
            {t('Eliminar definitivamente')}
          </button>
        </>
      }
    >
      <form id="delete-company" className="stack" onSubmit={(e) => { e.preventDefault(); if (matches) del.mutate() }}>
        <div className="alert">{t('Esta acción no se puede deshacer.')}</div>
        <ErrorBox error={del.error} />
        <Field label={t('Escribe «{company}» para confirmar', { company: me?.company ?? '' })}>
          <input className="input" autoComplete="off" required value={confirm} onChange={(e) => setConfirm(e.target.value)} />
        </Field>
        <Field label={t('Contraseña')}>
          <input className="input" type="password" autoComplete="current-password" required value={password} onChange={(e) => setPassword(e.target.value)} />
        </Field>
      </form>
    </Modal>
  )
}
