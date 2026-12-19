// Datos públicos del autor (pantalla /autor y pie de la aplicación).
export const author = {
  name: 'Luis Fernando Posada Cano',
  initials: 'LP',
  title: 'Full Stack Engineer',
  stack: 'Go, Node.js, React, React Native, TypeScript, PostgreSQL, AWS',
  city: 'Medellín, Colombia',
  email: 'luisposadacano12@gmail.com',
  linkedin: 'https://www.linkedin.com/in/luis-fernando-posada-cano-202657168/',
  github: 'https://github.com/lfposadac',
  repo: 'https://github.com/lfposadac/orbita-erp',
  // Datos del responsable del tratamiento para los documentos legales
  // (Decreto 1074 de 2015, art. 2.2.2.25.3.1). Dirección y teléfono son
  // obligatorios en la política de datos: mientras estén vacíos, la página
  // muestra «Pendiente de publicación» (ver docs/compliance/legal-privacy-audit.md).
  legal: {
    domicile: 'Medellín, Antioquia, Colombia',
    address: '',
    phone: '',
  },
} as const
