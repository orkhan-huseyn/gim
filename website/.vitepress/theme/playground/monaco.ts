// Monaco, loaded on demand by the playground. Only the editor core and a few
// editing features: no TypeScript, CSS, HTML or JSON services, no other
// languages. Pun is coloured by the site's own TextMate grammar through Shiki.
import * as monaco from 'monaco-editor/editor/editor.api.js'
import 'monaco-editor/editor/contrib/bracketMatching/browser/bracketMatching.js'
import 'monaco-editor/editor/contrib/clipboard/browser/clipboard.js'
import 'monaco-editor/editor/contrib/comment/browser/comment.js'
import 'monaco-editor/editor/contrib/contextmenu/browser/contextmenu.js'
import 'monaco-editor/editor/contrib/folding/browser/folding.js'
import 'monaco-editor/editor/contrib/hover/browser/hoverContribution.js'
import 'monaco-editor/editor/contrib/linesOperations/browser/linesOperations.js'
import 'monaco-editor/editor/contrib/multicursor/browser/multicursor.js'
import 'monaco-editor/editor/contrib/wordOperations/browser/wordOperations.js'
import 'monaco-editor/features/find/register.js'
import 'monaco-editor/features/codicon/register.js'
import EditorWorker from 'monaco-editor/editor/editor.worker.js?worker'
import { shikiToMonaco } from '@shikijs/monaco'
import { createHighlighterCore } from 'shiki/core'
import { createJavaScriptRegexEngine } from 'shiki/engine/javascript'
import pun from '../../pun.tmLanguage.json'
import theme from '../../pun-theme.json'

self.MonacoEnvironment = { getWorker: () => new EditorWorker() }

let ready: Promise<void> | undefined
function setup() {
  return (ready ??= (async () => {
    monaco.languages.register({ id: 'pun', extensions: ['.pun'] })
    monaco.languages.setLanguageConfiguration('pun', {
      comments: { lineComment: '#' },
      brackets: [['(', ')'], ['[', ']'], ['{', '}']],
      autoClosingPairs: [
        { open: '(', close: ')' },
        { open: '[', close: ']' },
        { open: '{', close: '}' },
        { open: '"', close: '"', notIn: ['string'] },
      ],
      // A line ending in ':' opens an indented block.
      onEnterRules: [{ beforeText: /:\s*(#.*)?$/, action: { indentAction: monaco.languages.IndentAction.Indent } }],
      folding: { offSide: true },
    })
    const highlighter = await createHighlighterCore({
      langs: [pun as any],
      themes: [theme as any],
      engine: createJavaScriptRegexEngine(),
    })
    shikiToMonaco(highlighter, monaco)
  })())
}

export async function createEditor(el: HTMLElement, value: () => string, onChange: (v: string) => void, onRun: () => void) {
  await setup()
  const editor = monaco.editor.create(el, {
    value: value(), // read after setup, so text typed meanwhile is kept
    language: 'pun',
    theme: 'pun-night',
    fontFamily: 'JetBrains Mono, ui-monospace, monospace',
    fontSize: 14,
    lineHeight: 22,
    tabSize: 4,
    insertSpaces: true,
    minimap: { enabled: false },
    scrollBeyondLastLine: false,
    automaticLayout: true,
    padding: { top: 16, bottom: 16 },
  })
  editor.onDidChangeModelContent(() => onChange(editor.getValue()))
  editor.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.Enter, onRun)
  return editor
}
