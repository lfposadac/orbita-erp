import { useEffect, useRef, useState, type FormEvent } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { api } from '../../lib/api'
import { PageHead } from '../../components/Layout'
import { SafeMarkdown } from '../../components/SafeMarkdown'
import { t } from '../../i18n'

interface Msg {
  role: 'user' | 'assistant'
  content: string
  steps?: { tool: string; ok: boolean }[]
  /** La respuesta todavía está llegando. */
  streaming?: boolean
  error?: boolean
}

const toolLabel = (): Record<string, string> => ({
  resumen_ventas: t('ventas'),
  productos_mas_vendidos: t('productos'),
  embudo_ventas: t('pipeline'),
  stock_bajo: t('inventario'),
  facturas_vencidas: t('cartera'),
  resumen_clientes: t('clientes'),
  actividades_pendientes: t('actividades'),
})

const suggestions = () => [
  t('¿Cuánto vendimos este mes y quién vendió más?'),
  t('¿Qué facturas están vencidas y cuánto suman?'),
  t('¿Qué productos debo reponer?'),
  t('¿Cuáles son mis 5 mejores clientes?'),
  t('¿Cómo está el pipeline y cuánto esperamos cerrar?'),
]

export default function AssistantPage() {
  const status = useQuery({ queryKey: ['ai-status'], queryFn: () => api.get<{ enabled: boolean; model?: string }>('/ai/status') })
  const [messages, setMessages] = useState<Msg[]>([])
  const [input, setInput] = useState('')
  const logRef = useRef<HTMLDivElement>(null)

  const abort = useRef<AbortController | null>(null)
  useEffect(() => () => abort.current?.abort(), [])

  /** Actualiza la respuesta en curso (siempre el último mensaje). */
  const patchLast = (fn: (m: Msg) => Msg) => setMessages((ms) => ms.map((m, i) => (i === ms.length - 1 ? fn(m) : m)))

  // La respuesta llega en streaming: texto, herramientas consultadas y fin.
  const chat = useMutation({
    mutationFn: (history: Msg[]) => {
      const ctrl = new AbortController()
      abort.current = ctrl
      return api.chatStream(
        { messages: history.map(({ role, content }) => ({ role, content })) },
        {
          onDelta: (text) => patchLast((m) => ({ ...m, content: m.content + text })),
          onReset: () => patchLast((m) => ({ ...m, content: '' })),
          onStep: (step) => patchLast((m) => ({ ...m, steps: [...(m.steps ?? []), step] })),
        },
        ctrl.signal,
      )
    },
    onSuccess: (r) => patchLast((m) => ({ ...m, content: r.answer, steps: r.steps, streaming: false })),
    onError: (e) =>
      patchLast((m) =>
        abort.current?.signal.aborted
          ? { ...m, content: m.content || t('Respuesta detenida.'), streaming: false }
          : { ...m, content: t('No pude responder: {error}', { error: e.message }), streaming: false, error: true },
      ),
  })

  useEffect(() => {
    logRef.current?.scrollTo({ top: logRef.current.scrollHeight, behavior: 'smooth' })
  }, [messages])

  function ask(text: string) {
    const q = text.trim()
    if (!q || chat.isPending) return
    const history = [...messages.filter((m) => !m.error), { role: 'user' as const, content: q }]
    setMessages([...messages, { role: 'user', content: q }, { role: 'assistant', content: '', steps: [], streaming: true }])
    setInput('')
    chat.mutate(history)
  }
  function submit(e: FormEvent) {
    e.preventDefault()
    ask(input)
  }

  if (status.data && !status.data.enabled) {
    return (
      <>
        <PageHead title={t('Asistente')} />
        <div className="panel panel-body stack" style={{ maxWidth: 680 }}>
          <h2>{t('El asistente no está configurado')}</h2>
          <p>
            {t('Órbita funciona con cualquier modelo compatible con la API de OpenAI. Para activarlo, define estas variables en el servidor y reinícialo:')}
          </p>
          <pre className="small" style={{ background: 'var(--bg)', border: '1px solid var(--line)', padding: 12, overflowX: 'auto' }}>
            {`# Local y gratis, con Ollama
AI_BASE_URL=http://ollama:11434/v1
AI_MODEL=llama3.2:3b

# O cualquier proveedor en la nube
AI_BASE_URL=https://api.openai.com/v1
AI_API_KEY=...
AI_MODEL=gpt-4o-mini`}
          </pre>
          <p className="muted small">{t('El resto del sistema funciona igual sin asistente.')}</p>
        </div>
      </>
    )
  }

  return (
    <>
      <PageHead title={t('Asistente')} subtitle={t('Pregunta por tus ventas, cartera, inventario o pipeline. Solo consulta datos; nunca modifica nada.') + (status.data?.model ? ' ' + t('Modelo: {model}.', { model: status.data.model }) : '')} />
      <div className="chat">
        {/* aria-busy: el lector de pantalla anuncia la respuesta completa, no cada fragmento. */}
        <div className="chat-log" ref={logRef} aria-live="polite" aria-busy={chat.isPending}>
          {messages.length === 0 && (
            <div className="stack" style={{ margin: 'auto', maxWidth: 560, textAlign: 'center' }}>
              <h2>{t('¿Qué quieres saber de tu negocio?')}</h2>
              <div className="suggestions" style={{ justifyContent: 'center' }}>
                {suggestions().map((s) => (
                  <button key={s} onClick={() => ask(s)}>
                    {s}
                  </button>
                ))}
              </div>
            </div>
          )}
          {messages.map((m, i) => (
            <div key={i} className={`msg ${m.role}`}>
              {m.role === 'assistant' ? (
                m.content ? <SafeMarkdown>{m.content}</SafeMarkdown> : m.streaming && <span className="muted">{m.steps?.length ? t('Redactando la respuesta…') : t('Consultando tus datos…')}</span>
              ) : (
                m.content
              )}
              {m.steps && m.steps.length > 0 && (
                <div className="steps">{t('Consultó: {tools}', { tools: [...new Set(m.steps.map((s) => toolLabel()[s.tool] ?? s.tool))].join(', ') })}</div>
              )}
            </div>
          ))}
        </div>
        <form className="chat-form" onSubmit={submit}>
          <input className="input" value={input} onChange={(e) => setInput(e.target.value)} placeholder={t('Escribe tu pregunta…')} aria-label={t('Pregunta para el asistente')} maxLength={4000} />
          {chat.isPending ? (
            <button type="button" className="btn" onClick={() => abort.current?.abort()}>
              {t('Detener')}
            </button>
          ) : (
            <button className="btn primary" disabled={!input.trim()}>
              {t('Preguntar')}
            </button>
          )}
        </form>
      </div>
    </>
  )
}
