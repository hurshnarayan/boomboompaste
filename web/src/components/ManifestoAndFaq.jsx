import { useState } from 'react'
import { BUILTIN_PRESETS } from '../utils/ruleParser'
import { MiniSoundSystem } from './SoundSystems'

const SOUND_BY_PRESET = ['drum', 'soundbar', 'boombox', 'drumkit', 'speaker']

const FAQS = [
  {
    q: 'does my photo or signature ever get uploaded anywhere?',
    a: 'never. boomboompaste runs 100% locally on your own computer. there is no cloud server, no upload queue, and no account required—critical for personal ids, passports, and signatures.',
  },
  {
    q: 'why does upscayl run before resizing instead of after?',
    a: 'standard resizers stretch a tiny or blurry crop straight to the target size, leaving jagged pixels and blocky artifacts. running real-esrgan on your gpu first reconstructs clean edges before catmull-rom downsampling and kb targeting.',
  },
  {
    q: 'how does the one-line rule bar work?',
    a: 'just type what the website asked for—like "200x230 20-50kb jpg", "512x512 <=200kb webp", or a preset keyword like "passport" or "signature"—and hit enter.',
  },
  {
    q: 'how does instant clipboard paste save time?',
    a: 'on windows 11, boomboompaste copies the verified output file (CF_HDROP) straight to your clipboard as soon as it finishes, so you can press Ctrl+V directly into file upload forms.',
  },
  {
    q: 'why images only—no pdfs for now?',
    a: 'focusing strictly on images (jpg, png, webp) keeps the core drop-fix-paste workflow instant, reliable, and deeply polished.',
  },
]

export default function ManifestoAndFaq() {
  const [openIdx, setOpenIdx] = useState(0)
  const [copiedId, setCopiedId] = useState('')

  const copyRule = async (preset) => {
    try {
      await navigator.clipboard?.writeText(preset.rule)
    } catch {
      // Ignore clipboard write errors in restricted contexts
    }
    setCopiedId(preset.id)
    setTimeout(() => setCopiedId(''), 1400)
  }

  return (
    <>
      <div className="dashed-rule" />

      {/* Privacy / Manifesto Lab Note */}
      <section className="privacy-section" id="privacy">
        <div className="privacy-badge-row">
          <span className="section-pill">
            <i className="fa-solid fa-shield-halved" /> zero server promise
          </span>
        </div>

        <div className="lab-note-stage">
          <MiniSoundSystem type="drum" className="note-sound-left" title="Snare Drum — click for boom!" />
          <MiniSoundSystem type="turntable" className="note-sound-right" title="Turntable — click for spin!" />
          <article className="lab-note-window">
          <div className="lab-note-bar">
            <div className="portal-dots">
              <span />
              <span />
              <span />
            </div>
            <span>lab-manifesto.txt — local only</span>
            <span className="note-stamp">
              <i className="fa-solid fa-lock" /> offline
            </span>
          </div>

          <div className="lab-note-body">
            <h3>
              your id photos shouldn&apos;t visit random ad-filled websites just to lose 15 kilobytes.
            </h3>
            <p>
              every time a portal asks for <code>200x230 20-50kb jpg</code>, people end up uploading passport photos and signatures to strangers&apos; servers, guessing settings, and hoping the result isn&apos;t blurry.
            </p>
            <p>
              boomboompaste puts the whole studio on your own machine:{' '}
              <mark className="marker-highlight">
                nothing ever reaches a server, there are zero usage limits, and your own gpu does the heavy lifting for free.
              </mark>
            </p>

            <div className="manifesto-stats-grid">
              <div className="m-stat">
                <strong>0 KB</strong>
                <span>uploaded to cloud</span>
              </div>
              <div className="m-stat">
                <strong>$0</strong>
                <span>forever · no limits</span>
              </div>
              <div className="m-stat">
                <strong>1 line</strong>
                <span>rule + Enter workflow</span>
              </div>
              <div className="m-stat">
                <strong>4×</strong>
                <span>local real-esrgan gpu</span>
              </div>
            </div>
          </div>
        </article>
        </div>
      </section>

      <div className="dashed-rule" />

      {/* Preset Library */}
      <section className="presets-section">
        <div className="section-header-center">
          <span className="section-pill">
            <i className="fa-solid fa-layer-group" /> built-in presets
          </span>
          <h2>one-line rules for every strict portal</h2>
          <p>click any preset card to copy its one-line rule straight to your clipboard.</p>
        </div>

        <div className="presets-gallery">
          {BUILTIN_PRESETS.map((p, idx) => (
            <button
              type="button"
              key={p.id}
              className="preset-card"
              onClick={() => copyRule(p)}
            >
              <div className="preset-card-top">
                <span className="preset-icon">
                  <i className={p.icon} />
                </span>
                <MiniSoundSystem
                  type={SOUND_BY_PRESET[idx % SOUND_BY_PRESET.length]}
                  className="preset-mini-sound"
                />
                <span className="preset-arrow">
                  <i className={copiedId === p.id ? 'fa-solid fa-check' : 'fa-regular fa-copy'} />
                </span>
              </div>
              <h4>{p.label}</h4>
              <p className="preset-portal">{p.portalExample}</p>
              <code className="preset-code">{copiedId === p.id ? 'copied rule!' : p.rule}</code>
            </button>
          ))}
        </div>
      </section>

      <div className="dashed-rule" />

      {/* Colorful FAQ Section + Relatable Portal Memes */}
      <section className="faq-section" id="faq">
        <div className="faq-colorful-backdrop">
          <MiniSoundSystem type="drum" className="faq-drum-tl" title="Snare Drum — click for boom!" />
          <MiniSoundSystem type="drumkit" className="faq-drum-br" title="Neon Bongos — click for beat!" />
          <div className="section-header-center">
            <span className="section-pill">
              <i className="fa-regular fa-circle-question" /> faq
            </span>
            <h2>frequently asked questions</h2>
          </div>

          <div className="faq-stage-grid">
            {/* Left Memes Column */}
            <div className="faq-memes-col left-memes">
              <div className="meme-card meme-tilt-l">
                <div className="meme-header meme-red">
                  <i className="fa-solid fa-face-grimace" /> portal upload mood
                </div>
                <p className="meme-top">GOVT PORTAL: &ldquo;20–50 KB JPG ONLY&rdquo;</p>
                <div className="meme-reaction">
                  <span>my 4.8 MB selfie:</span>
                  <strong>(╯°□°)╯ ︵ ┻━┻</strong>
                </div>
                <div className="meme-punchline">
                  <i className="fa-solid fa-bolt" /> boomboompaste → 34.2 KB ✓
                </div>
              </div>

              <div className="meme-card meme-tilt-r">
                <div className="meme-header meme-violet">
                  <i className="fa-solid fa-wand-magic-sparkles" /> pixel quality check
                </div>
                <div className="meme-split-panels">
                  <div className="msp-bad">
                    <span>❌ normal resizer</span>
                    <strong className="msp-blur">144p potato</strong>
                  </div>
                  <div className="msp-good">
                    <span>✅ upscayl first</span>
                    <strong>4× crisp hd</strong>
                  </div>
                </div>
              </div>
            </div>

            {/* Center Colorful FAQ Tiles */}
            <div className="faq-list">
              {FAQS.map((item, idx) => {
                const isOpen = openIdx === idx
                return (
                  <div
                    className={`faq-item faq-color-${idx} ${isOpen ? 'open' : ''}`}
                    key={item.q}
                  >
                    <button
                      type="button"
                      className="faq-trigger"
                      aria-expanded={isOpen}
                      onClick={() => setOpenIdx(isOpen ? -1 : idx)}
                    >
                      <span>{item.q}</span>
                      <span className="faq-icon">
                        <i className={isOpen ? 'fa-solid fa-xmark' : 'fa-solid fa-plus'} />
                      </span>
                    </button>
                    {isOpen && <div className="faq-answer">{item.a}</div>}
                  </div>
                )
              })}
            </div>

            {/* Right Memes Column */}
            <div className="faq-memes-col right-memes">
              <div className="meme-card meme-tilt-r">
                <div className="meme-header meme-amber">
                  <i className="fa-solid fa-triangle-exclamation" /> strict validator
                </div>
                <p className="meme-top">UPLOADED: 201×230 PX</p>
                <div className="meme-jail-stamp">1PX OFF = REJECTED</div>
                <div className="meme-punchline">
                  <i className="fa-solid fa-bullseye" /> exact 200×230 px lock
                </div>
              </div>

              <div className="meme-card meme-tilt-l">
                <div className="meme-header meme-emerald">
                  <i className="fa-solid fa-keyboard" /> ctrl+v speedrun
                </div>
                <div className="meme-chad-box">
                  <span className="chad-face">(⌐■_■)</span>
                  <p>&ldquo;drop → enter → ctrl+v&rdquo;</p>
                </div>
                <div className="meme-punchline">
                  <i className="fa-solid fa-trophy" /> accepted first try · 0.8s
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>
    </>
  )
}
