import { useState } from 'react'
import { MiniSoundSystem } from './SoundSystems'

const KEYCAP_LETTERS = [
  { key: 'B', label: 'drop', color: 'cobalt' },
  { key: 'O', label: 'upscayl', color: 'dark' },
  { key: 'O', label: 'crop', color: 'dark' },
  { key: 'M', label: 'fit', color: 'emerald' },
  { key: 'P', label: 'verify', color: 'dark' },
  { key: 'A', label: 'copy', color: 'dark' },
  { key: 'S', label: 'ctrl+v', color: 'amber' },
  { key: 'T', label: 'exact', color: 'dark' },
  { key: 'E', label: 'done', color: 'cobalt' },
]

export default function FooterMatrix() {
  const [litKeys, setLitKeys] = useState({})
  const [clicks, setClicks] = useState(0)

  const toggleKey = (idx) => {
    setClicks((c) => c + 1)
    setLitKeys((prev) => ({ ...prev, [idx]: !prev[idx] }))
  }

  return (
    <footer className="site-footer">
      <div className="footer-grid">
        <div className="footer-brand-col">
          <div className="brand-lockup">
            <span className="brand-word">Sizzie</span>
          </div>
          <p className="footer-pitch">
            drop an image, get exactly what the website wants, and keep it on your computer.
          </p>
        </div>

        <div className="footer-col">
          <h5>product</h5>
          <a href="#showreel">walkthrough</a>
          <a href="#walkthrough-rule">workflow</a>
          <a href="#walkthrough-upscayl">upscayl gpu</a>
        </div>

        <div className="footer-col">
          <h5>legal</h5>
          <a href="/pricing/">pricing</a>
          <a href="/terms/">terms of service</a>
          <a href="/privacy/">privacy policy</a>
          <a href="/refunds/">refunds &amp; cancellations</a>
          <a href="/contact/">contact</a>
        </div>

        <div className="footer-col">
          <h5>how it works</h5>
          <a href="#privacy">local image processing</a>
          <a href="#faq">image files stay on-device</a>
          <span>Dodo checkout when available</span>
        </div>
      </div>

      {/* Signature Interactive Mechanical Keycap Finale */}
      <div className="keycap-matrix-wrap">
        <div className="keycap-matrix-label">
          <span>
            <i className="fa-solid fa-keyboard" /> click keys to snap · drop. fix. paste.
          </span>
          <div className="footer-sounds-row">
            <MiniSoundSystem type="drum" title="Snare Drum — click for boom!" />
            <MiniSoundSystem type="boombox" title="BoomBoom Box — click for beat" />
            <MiniSoundSystem type="drumkit" title="Bongos — click for tap!" />
            <MiniSoundSystem type="soundbar" title="Soundbar — click for chime" />
            <MiniSoundSystem type="subwoofer" title="Subwoofer — click for bass" />
          </div>
          {clicks > 0 && (
            <span className="matrix-easter">
              <i className="fa-solid fa-bolt" /> {clicks}× ready to paste!
            </span>
          )}
        </div>

        <div className="keycap-matrix" role="group" aria-label="Interactive Sizzie keycaps">
          {KEYCAP_LETTERS.map((item, idx) => (
            <button
              type="button"
              key={`${item.key}-${idx}`}
              className={`matrix-key key-${item.color} ${litKeys[idx] ? 'lit' : ''}`}
              onClick={() => toggleKey(idx)}
            >
              <span className="mk-top">{item.key}</span>
              <span className="mk-sub">{item.label}</span>
            </button>
          ))}
        </div>
      </div>

      <div className="footer-bottom">
        <span>Sizzie · desktop image studio</span>
        <span>
          <i className="fa-solid fa-lock" /> image files stay on your device
        </span>
      </div>
    </footer>
  )
}
