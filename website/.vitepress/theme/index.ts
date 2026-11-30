import DefaultTheme from 'vitepress/theme'
import './style.css'
import './home.css'

// Start downloading the playground's editor when a link to it is hovered or
// focused, so it is usually ready by the time the page opens.
if (typeof window !== 'undefined') {
  const warm = (e: Event) => {
    if (!(e.target as Element).closest?.('a[href*="/playground"]')) return
    import('./playground/monaco')
    removeEventListener('pointerover', warm)
    removeEventListener('focusin', warm)
  }
  addEventListener('pointerover', warm)
  addEventListener('focusin', warm)
}

export default DefaultTheme
