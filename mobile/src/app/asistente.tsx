import { useRef, useState, type ComponentRef } from "react"
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, Text, TextInput, View } from 'react-native'
import { useMutation, useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { c, space } from '@/lib/theme'
import { Button, Card, Loading, s } from '@/components/ui'
import { t } from '@/i18n'

interface Msg {
  role: 'user' | 'assistant'
  content: string
}

const suggestions = () => [t('¿Qué productos debo reponer?'), t('¿Qué facturas están vencidas?'), t('¿Quiénes son mis mejores clientes?')]

export default function Asistente() {
  const status = useQuery({ queryKey: ['ai-status'], queryFn: () => api.get<{ enabled: boolean; model?: string }>('/ai/status') })
  const [msgs, setMsgs] = useState<Msg[]>([])
  const [input, setInput] = useState('')
  const scroll = useRef<ComponentRef<typeof ScrollView>>(null)
  const chat = useMutation({
    mutationFn: (history: Msg[]) => api.post<{ answer: string }>('/ai/chat', { messages: history }),
    onSuccess: (r) => setMsgs((m) => [...m, { role: 'assistant', content: r.answer }]),
    onError: (e) => setMsgs((m) => [...m, { role: 'assistant', content: t('No pude responder: {error}', { error: e.message }) }]),
  })
  const ask = (text: string) => {
    const q = text.trim()
    if (!q || chat.isPending) return
    const next = [...msgs, { role: 'user' as const, content: q }]
    setMsgs(next)
    setInput('')
    chat.mutate(next)
  }

  if (status.isLoading) return <Loading />
  if (status.data && !status.data.enabled) {
    return (
      <ScrollView contentContainerStyle={[s.maxWidth, { padding: space.l }]}>
        <Card title={t('Asistente no activo en esta demo')}>
          <View style={{ padding: space.l, gap: space.m }}>
            <Text style={s.body}>
              {t('Órbita incluye un asistente que responde preguntas sobre el negocio consultando los datos con herramientas de solo lectura. Funciona con cualquier modelo compatible con la API de OpenAI: Ollama local y gratuito, OpenAI, Groq, DeepSeek…')}
            </Text>
            <Text style={s.body}>
              {t('Esta demo pública corre en un servidor gratuito sin modelo de IA. En una instalación propia se activa con dos variables: AI_BASE_URL y AI_MODEL.')}
            </Text>
          </View>
        </Card>
      </ScrollView>
    )
  }
  return (
    <KeyboardAvoidingView style={{ flex: 1 }} behavior={Platform.OS === 'ios' ? 'padding' : undefined} keyboardVerticalOffset={90}>
      <ScrollView ref={scroll} onContentSizeChange={() => scroll.current?.scrollToEnd()} contentContainerStyle={[s.maxWidth, { padding: space.l, gap: space.m }]}>
        {msgs.length === 0 && (
          <View style={{ gap: space.s }}>
            <Text style={s.h2}>{t('¿Qué quieres saber de tu negocio?')}</Text>
            {suggestions().map((q) => (
              <Pressable key={q} onPress={() => ask(q)} style={{ borderWidth: 1, borderColor: c.line, paddingHorizontal: 14, paddingVertical: 8, backgroundColor: c.surface2, alignSelf: 'flex-start' }}>
                <Text style={{ color: c.ink2 }}>{q}</Text>
              </Pressable>
            ))}
          </View>
        )}
        {msgs.map((m, i) => (
          <View key={i} style={{ alignSelf: m.role === 'user' ? 'flex-end' : 'flex-start', maxWidth: '88%', backgroundColor: m.role === 'user' ? c.violet : c.surface2, padding: 12, borderWidth: m.role === 'user' ? 0 : 1, borderColor: c.lineSoft }}>
            <Text style={{ color: m.role === 'user' ? '#fff' : c.ink, fontSize: 15, lineHeight: 21 }}>{m.content}</Text>
          </View>
        ))}
        {chat.isPending && <Text style={s.muted}>{t('Consultando tus datos…')}</Text>}
      </ScrollView>
      <View style={[s.maxWidth, { flexDirection: 'row', gap: 8, padding: space.m, borderTopWidth: 1, borderTopColor: c.line, backgroundColor: c.surface }]}>
        <TextInput style={[s.input, { flex: 1 }]} value={input} onChangeText={setInput} placeholder={t('Escribe tu pregunta')} onSubmitEditing={() => ask(input)} accessibilityLabel={t('Pregunta')} />
        <Button label={t('Enviar')} kind="primary" onPress={() => ask(input)} disabled={!input.trim()} busy={chat.isPending} />
      </View>
    </KeyboardAvoidingView>
  )
}
