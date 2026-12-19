import { useState } from 'react'
import { Link } from 'react-router'
import { notice } from '../lib/storage'
import { t } from '../i18n'

/**
 * Aviso informativo de almacenamiento. Órbita no usa cookies ni rastreadores,
 * así que no hay nada que aceptar: un botón «Aceptar cookies» pediría permiso
 * para algo que no ocurre. El aviso no bloquea la pantalla, se cierra con un
 * clic y no vuelve a aparecer.
 */
export function StorageNotice() {
  const [open, setOpen] = useState(() => !notice.seen())
  if (!open) return null
  return (
    <section className="storage-notice" aria-labelledby="storage-notice-title">
      <h2 id="storage-notice-title">{t('Sin cookies ni rastreadores')}</h2>
      <p>{t('Órbita solo guarda en tu navegador tu sesión y tu idioma, lo necesario para funcionar. No usa analítica ni publicidad.')}</p>
      <div className="row">
        <button
          className="btn small primary"
          onClick={() => {
            notice.dismiss()
            setOpen(false)
          }}
        >
          {t('Entendido')}
        </button>
        <Link className="btn small" to="/legal/cookies">
          {t('Ver qué se guarda')}
        </Link>
      </div>
    </section>
  )
}
