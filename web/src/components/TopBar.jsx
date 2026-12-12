import { useEffect, useState } from 'react'
import { BUILTIN_PRESETS } from '../utils/ruleParser'

const NAV_LINKS = [
  { href: '#showreel', label: 'walkthrough', icon: 'fa-solid fa-circle-play' },
  { href: '#walkthrough-rule', label: 'workflow', icon: 'fa-solid fa-bolt' },
  { href: '#walkthrough-upscayl', label: 'upscayl', icon: 'fa-solid fa-wand-magic-sparkles' },
  { href: '#privacy', label: 'privacy', icon: 'fa-solid fa-shield-halved' },
  { href: '/pricing/', label: 'pricing', icon: 'fa-solid fa-tag' },
  { href: '#faq', label: 'faq', icon: 'fa-regular fa-circle-question' },
]

function formatNow() {
  return new Date().toLocaleTimeString([], {
    hour: 'numeric',
    minute: '2-digit',
  })
}

export default function TopBar() {
  const [scrolled, setScrolled] = useState(false)
  const [deckOpen, setDeckOpen] = useState(false)
  const [copiedId, setCopiedId] = useState('')
  const [nowLabel, setNowLabel] = useState(formatNow)

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 28)
    window.addEventListener('scroll', onScroll, { passive: true })
    const timer = setInterval(() => setNowLabel(formatNow()), 30000)
    return () => {
      window.removeEventListener('scroll', onScroll)
      clearInterval(timer)
    }
  }, [])

  const jumpTo = (href) => {
    setDeckOpen(false)
    if (href.startsWith('/')) {
      window.location.assign(href)
      return
    }
    const target = document.querySelector(href)
    if (target) target.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }

  const copyPresetRule = async (preset) => {
    try {
      await navigator.clipboard?.writeText(preset.rule)
    } catch {
      // Ignore clipboard permission errors in non-HTTPS environments
    }
    setCopiedId(preset.id)
    setTimeout(() => setCopiedId(''), 1400)
  }

  return (
    <>
      <header className={`topbar ${scrolled ? 'topbar-scrolled' : ''}`}>
        <div className="topbar-inner">
          <div className="topbar-left">
            <a
              href="#top"
              className="brand-lockup"
              onClick={(e) => {
                e.preventDefault()
                window.scrollTo({ top: 0, behavior: 'smooth' })
              }}
            >
              <span className="brand-word">Sizzie</span>
            </a>

            <nav className="topbar-nav" aria-label="Primary">
              {NAV_LINKS.map((item) => (
                <a
                  key={item.href}
                  href={item.href}
                  className="topbar-link"
                  onClick={(e) => {
                    e.preventDefault()
                    jumpTo(item.href)
                  }}
                >
                  {item.label}
                </a>
              ))}
            </nav>
          </div>

          <span className="topbar-center-mark" aria-hidden="true">
            ^◡^
          </span>

          <div className="topbar-right">
            <div className="topbar-os-icons" aria-hidden="true">
              <i className="fa-solid fa-wifi" />
              <i className="fa-solid fa-headphones" />
              <i className="fa-solid fa-volume-high" />
              <i className="fa-solid fa-battery-three-quarters" />
              <span>{nowLabel}</span>
            </div>

            <a
              href="#showreel"
              className="topbar-text-cta"
              onClick={(e) => {
                e.preventDefault()
                jumpTo('#showreel')
              }}
            >
              get Sizzie
            </a>

            <button
              type="button"
              className="deck-toggle"
              aria-label="Toggle control deck"
              aria-expanded={deckOpen}
              onClick={() => setDeckOpen((v) => !v)}
            >
              <i className={deckOpen ? 'fa-solid fa-xmark' : 'fa-solid fa-grip'} />
            </button>
          </div>
        </div>
      </header>

      {deckOpen && (
        <div className="control-deck-backdrop" onClick={() => setDeckOpen(false)}>
          <div className="control-deck" onClick={(e) => e.stopPropagation()}>
            <div className="deck-head">
              <div>
                <p className="deck-kicker">control deck</p>
                <h3>quick rules &amp; reels</h3>
              </div>
              <button
                type="button"
                className="deck-close"
                onClick={() => setDeckOpen(false)}
                aria-label="Close control deck"
              >
                <i className="fa-solid fa-xmark" />
              </button>
            </div>

            <div className="deck-widgets">
              <div className="deck-widget">
                <i className="fa-solid fa-microchip" />
                <div>
                  <strong>local vulkan gpu</strong>
                  <span>real-esrgan ncnn</span>
                </div>
              </div>
              <div className="deck-widget">
                <i className="fa-solid fa-lock" />
                <div>
                  <strong>offline privacy</strong>
                  <span>nothing leaves your pc</span>
                </div>
              </div>
            </div>

            <p className="deck-sublabel">click any preset rule to copy</p>
            <div className="deck-presets">
              {BUILTIN_PRESETS.map((p) => (
                <button
                  key={p.id}
                  type="button"
                  className="deck-preset-btn"
                  onClick={() => copyPresetRule(p)}
                >
                  <i className={p.icon} />
                  <span>{p.label}</span>
                  <code>{copiedId === p.id ? 'copied!' : p.rule}</code>
                </button>
              ))}
            </div>

            <div className="deck-links">
              {NAV_LINKS.map((item) => (
                <button
                  key={item.href}
                  type="button"
                  className="deck-nav-pill"
                  onClick={() => jumpTo(item.href)}
                >
                  <i className={item.icon} />
                  <span>{item.label}</span>
                </button>
              ))}
            </div>
          </div>
        </div>
      )}
    </>
  )
}
