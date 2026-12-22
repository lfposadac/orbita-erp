import { afterEach, describe, expect, it, vi } from 'vitest'
import { webTokenStorage } from './tokens'

afterEach(() => {
  webTokenStorage.clear()
  sessionStorage.clear()
  localStorage.clear()
})

describe('webTokenStorage', () => {
  it('guarda el refresh token en sessionStorage y nada en localStorage', () => {
    webTokenStorage.save('r1')
    expect(sessionStorage.getItem('orbita.refresh')).toBe('r1')
    expect(webTokenStorage.load()).toBe('r1')
    expect(localStorage.length).toBe(0)
  })

  it('al cerrar sesión borra el token y los formatos de versiones anteriores', () => {
    webTokenStorage.save('r1')
    sessionStorage.setItem('orbita.session', 'jwt-viejo')
    localStorage.setItem('orbita.token', 'jwt-viejo')

    webTokenStorage.clear()

    expect(webTokenStorage.load()).toBeNull()
    expect(sessionStorage.length).toBe(0)
    expect(localStorage.getItem('orbita.token')).toBeNull()
  })

  it('sin sessionStorage (modo privado estricto) la sesión vive en memoria', () => {
    vi.spyOn(window, 'sessionStorage', 'get').mockImplementation(() => {
      throw new DOMException('denegado', 'SecurityError')
    })
    webTokenStorage.save('r2')
    expect(webTokenStorage.load()).toBe('r2')
    webTokenStorage.clear()
    expect(webTokenStorage.load()).toBeNull()
    vi.restoreAllMocks()
  })

  it('una recarga recupera el refresh token de sessionStorage', () => {
    sessionStorage.setItem('orbita.refresh', 'r3')
    expect(webTokenStorage.load()).toBe('r3')
  })
})
