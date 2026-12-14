// Ambient declaration for importing the local eslint rule from
// eslint.config.js (config-as-code has no .d.ts; the spec only needs
// the rule object's runtime shape).
declare module '*/eslint.config.js' {
  export const safeUrlBinding: {
    meta: {
      type: string
      docs: { description: string }
      schema: unknown[]
      messages: Record<string, string>
    }
    create: (context: {
      sourceCode?: {
        ast?: { templateBody?: unknown }
        getText(node: unknown): string
      }
      report(reportInfo: {
        node: unknown
        messageId: string
        data?: Record<string, string>
      }): void
    }) => Record<string, unknown>
  }
  export const noRawFontSize: {
    meta: {
      type: string
      docs: { description: string }
      schema: unknown[]
      messages: Record<string, string>
    }
    create: (context: unknown) => Record<string, unknown>
  }
  export const RAW_FONT_SIZE_ALLOWLIST: string[]
  const defaultExport: unknown[]
  export default defaultExport
}
