import { useState } from 'react'
import InteractiveVideoPlayer from './InteractiveVideoPlayer'
import { MiniSoundSystem } from './SoundSystems'
import skateBeforeImg from '../assets/skate-before.jpg'
import skateAfterImg from '../assets/skate-after.jpg'

function renderHeroReelScene({ time }) {
  const typedFull = '200x230 20-50kb jpg'
  const typingProgress = Math.max(0, Math.min(1, (time - 3.6) / 2.2))
  const typedText =
    time < 3.6 ? '' : typedFull.slice(0, Math.floor(typingProgress * typedFull.length))

  const hasSource = time >= 1.1
  const isProcessing = time >= 6.4 && time < 8.6
  const scanPct = isProcessing ? ((time - 6.4) / 2.2) * 100 : 100
  const isVerified = time >= 8.6
  const isPortalPasted = time >= 11.4

  let cursorX = 24
  let cursorY = 68
  if (time >= 1.0 && time < 3.5) {
    cursorX = 32
    cursorY = 44
  } else if (time >= 3.5 && time < 6.4) {
    cursorX = 43
    cursorY = 67
  } else if (time >= 6.4 && time < 10.5) {
    cursorX = 52
    cursorY = 67
  } else if (time >= 10.5) {
    cursorX = 79
    cursorY = 54
  }

  return (
    <div className="reel-desktop-scene">
      <div className="reel-bbp-window">
        <div className="reel-bbp-head">
          <span className={`reel-dot ${isProcessing ? 'busy' : 'ready'}`} />
          <strong>BoomBoomPaste</strong>
          <span className="reel-head-tag">
            {isProcessing ? 'Upscayl GPU' : isVerified ? 'Copied' : 'Local GPU'}
          </span>
        </div>

        <div className="reel-bbp-stage">
          {!hasSource ? (
            <div className="reel-drop-hint">
              <i className="fa-solid fa-paste" />
              <span>Press Ctrl+V or Drop Image</span>
            </div>
          ) : (
            <div className="reel-portrait-box">
              <div className="reel-photo-compare">
                <img
                  src={skateBeforeImg}
                  alt="Blurry original input"
                  className="reel-photo-img"
                  draggable={false}
                />
                {(isProcessing || isVerified) && (
                  <img
                    src={skateAfterImg}
                    alt="Enhanced sharp output"
                    className="reel-photo-img reel-photo-after"
                    style={{
                      clipPath: isVerified
                        ? 'inset(0 0 0 0)'
                        : `inset(0 0 ${Math.max(0, 100 - scanPct)}% 0)`,
                    }}
                    draggable={false}
                  />
                )}
              </div>
              {isProcessing && (
                <div className="reel-scan-beam" style={{ top: `${scanPct}%` }} />
              )}
              <span className={`reel-stage-badge ${isVerified ? 'sharp' : 'blurry'}`}>
                {isProcessing
                  ? 'Upscayl GPU...'
                  : isVerified
                    ? 'Fixed · Clear'
                    : 'Blurry Input'}
              </span>
              <span className="reel-dim-chip">
                {isVerified ? '200×230 · 34.2 KB · JPG' : '276×348 · blurry input'}
              </span>
            </div>
          )}
        </div>

        <div className="reel-rule-bar">
          <span>{typedText || '200x230 20-50kb jpg'}</span>
          {time >= 3.5 && time < 6.4 && <i className="reel-caret" />}
          <span className={`reel-run-pill ${time >= 6.1 && time < 6.6 ? 'pressed' : ''}`}>
            {isProcessing ? 'Fixing...' : 'Enter'}
          </span>
        </div>

        {isVerified && (
          <div className="reel-verified-row">
            <span>
              <i className="fa-solid fa-check" /> 200×230 ok
            </span>
            <span>
              <i className="fa-solid fa-check" /> 34.2 KB ok
            </span>
            <span>
              <i className="fa-solid fa-check" /> JPG ok
            </span>
          </div>
        )}
      </div>

      <div className="reel-portal-window">
        <div className="reel-portal-bar">
          <i className="fa-solid fa-lock" /> exam-portal.gov/upload
        </div>
        <div className="reel-portal-content">
          <p className="reel-portal-req">
            Required: <code>200×230 px</code>, <code>20–50 KB</code>, <code>JPG</code>
          </p>
          <div className={`reel-portal-drop ${isPortalPasted ? 'accepted' : ''}`}>
            {isPortalPasted ? (
              <div className="reel-portal-accepted-row">
                <img
                  src={skateAfterImg}
                  alt="Accepted clear photo"
                  className="reel-portal-thumb"
                  draggable={false}
                />
                <div className="reel-portal-accepted-meta">
                  <i className="fa-solid fa-circle-check" />
                  <strong>Photo Accepted!</strong>
                  <span>Pasted via Ctrl+V · 34.2 KB</span>
                </div>
              </div>
            ) : (
              <>
                <i className="fa-solid fa-cloud-arrow-up" />
                <span>{isVerified ? 'Press Ctrl+V to paste...' : 'Waiting for photo'}</span>
              </>
            )}
          </div>
        </div>
      </div>

      <div className="reel-cursor" style={{ left: `${cursorX}%`, top: `${cursorY}%` }}>
        <i className="fa-solid fa-arrow-pointer" />
        {time >= 0.8 && time < 2.2 && <span className="cursor-kbd">Ctrl+V</span>}
        {time >= 10.7 && time < 12.6 && <span className="cursor-kbd emerald">Ctrl+V!</span>}
      </div>
    </div>
  )
}

export default function HeroSection() {
  const [downloadPlatform, setDownloadPlatform] = useState('')
  const [hoveredReel, setHoveredReel] = useState('')

  const scrollTo = (selector) => {
    const el = document.querySelector(selector)
    if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }

  const toggleDownload = (platform) => {
    setDownloadPlatform((prev) => (prev === platform ? '' : platform))
  }

  // Only the 5 BoomBoomPaste mini-reel clips participate in the spotlight bulge
  const reelProps = (id, baseClass) => ({
    className: `${baseClass} spotlight-item ${
      hoveredReel ? (hoveredReel === id ? 'is-bulged' : 'is-dimmed') : ''
    }`,
    onMouseEnter: () => setHoveredReel(id),
    onMouseLeave: () => setHoveredReel(''),
  })

  return (
    <section className={`hero-section ${hoveredReel ? 'spotlight-on' : ''}`} id="top">
      {/* Soft colorful studio aura blobs */}
      <div className="hero-aura aura-blue" aria-hidden="true" />
      <div className="hero-aura aura-mint" aria-hidden="true" />
      <div className="hero-aura aura-amber" aria-hidden="true" />

      {/* Scattered Vibrant Sound Systems & Moving Drums */}
      <MiniSoundSystem type="drum" className="hero-sound hs-drum" title="Snare Drum — click for boom!" />
      <MiniSoundSystem type="drum" className="hero-sound hs-drum-left" title="Snare Drum — click for boom!" />
      <MiniSoundSystem type="drum" className="hero-sound hs-drum-right" title="Snare Drum — click for boom!" />
      <MiniSoundSystem type="drumkit" className="hero-sound hs-drumkit" title="Neon Bongos — click for beat!" />
      <MiniSoundSystem type="speaker" className="hero-sound hs-speaker" title="Studio Speaker — click for bass" />
      <MiniSoundSystem type="soundbar" className="hero-sound hs-soundbar" title="Vibrant Soundbar — click for chime" />
      <MiniSoundSystem type="boombox" className="hero-sound hs-boombox" title="BoomBoom Box — click for beat" />
      <MiniSoundSystem type="subwoofer" className="hero-sound hs-subwoofer" title="Subwoofer — click for sub-bass" />

      {/* Floating Mini-Reel Windows — 5 distinct sizes, orientations & unique visuals */}
      {/* 1. Tall Portrait: Photo Crop & Passport Specimen */}
      <button
        type="button"
        {...reelProps('clip-tl', 'hero-float-clip clip-tl')}
        onClick={() => scrollTo('#walkthrough-rule')}
      >
        <div className="mini-win-bar bar-sky">
          <span />
          <span />
          <span />
          <em className="mini-win-close">×</em>
        </div>
        <div className="mini-clip-body bg-portrait-card">
          <div className="portrait-crop-frame">
            <div className="pcf-face">
              <div className="pcf-head" />
              <div className="pcf-shoulders" />
            </div>
            <span className="pcf-badge">200×230</span>
          </div>
          <div className="portrait-bottom-tag">
            <i className="fa-solid fa-paste" /> Ctrl+V drop
          </div>
          <span className="mini-hover-pause">
            <i className="fa-solid fa-pause" />
          </span>
        </div>
        <span className="clip-filename">ctrl-v-drop.reel</span>
      </button>

      {/* 2. Compact 3:2 Frame: Upscayl GPU Laser */}
      <button
        type="button"
        {...reelProps('clip-tc', 'hero-float-clip clip-tc')}
        onClick={() => scrollTo('#walkthrough-upscayl')}
      >
        <div className="mini-win-bar bar-violet">
          <span />
          <span />
          <span />
          <em className="mini-win-close">×</em>
        </div>
        <div className="mini-clip-body bg-violet">
          <div className="mini-upscayl-split">
            <span className="mus-left">blur</span>
            <span className="mus-beam" />
            <span className="mus-right">4× crisp</span>
          </div>
          <div className="mini-scan-box">
            <i className="fa-solid fa-wand-magic-sparkles" />
            <span>Real-ESRGAN</span>
          </div>
          <span className="mini-hover-pause">
            <i className="fa-solid fa-play" />
          </span>
        </div>
        <span className="clip-filename">upscayl-gpu.reel</span>
      </button>

      {/* 3. Wide Cinema Frame: One-Line Rule Input */}
      <button
        type="button"
        {...reelProps('clip-tr', 'hero-float-clip clip-tr')}
        onClick={() => scrollTo('#walkthrough-rule')}
      >
        <div className="mini-win-bar bar-peach">
          <span />
          <span />
          <span />
          <em className="mini-win-close">×</em>
        </div>
        <div className="mini-clip-body bg-sunset">
          <div className="mini-rule-window">
            <div className="mrw-bar">
              <i className="fa-solid fa-terminal" />
              <code>200x230 20-50kb jpg</code>
              <span>Enter</span>
            </div>
            <div className="mrw-pills">
              <span>Govt Photo</span>
              <span>Signature</span>
              <span>Avatar</span>
            </div>
          </div>
          <span className="mini-hover-pause">
            <i className="fa-solid fa-pause" />
          </span>
        </div>
        <span className="clip-filename">one-line-rule.reel</span>
      </button>

      {/* 4. Medium 4:3 Desktop Frame: Local KB Target + Zero Uploads */}
      <button
        type="button"
        {...reelProps('clip-bl', 'hero-float-clip clip-bl')}
        onClick={() => scrollTo('#walkthrough-privacy')}
      >
        <div className="mini-win-bar bar-mint">
          <span />
          <span />
          <span />
          <em className="mini-win-close">×</em>
        </div>
        <div className="mini-clip-body bg-mint">
          <div className="mini-kb-meter">
            <div className="mkm-row">
              <span>Q64 · 34.2 KB</span>
              <i className="fa-solid fa-lock" />
            </div>
            <div className="mini-meter-bar">
              <div />
            </div>
            <small>0 bytes uploaded · local</small>
          </div>
          <span className="mini-hover-pause">
            <i className="fa-solid fa-play" />
          </span>
        </div>
        <span className="clip-filename">exact-kb-lock.reel</span>
      </button>

      {/* 5. Tall Vertical Card: Portal Form Paste Acceptance */}
      <button
        type="button"
        {...reelProps('clip-br', 'hero-float-clip clip-br')}
        onClick={() => scrollTo('#walkthrough-privacy')}
      >
        <div className="mini-win-bar bar-rose">
          <span />
          <span />
          <span />
          <em className="mini-win-close">×</em>
        </div>
        <div className="mini-clip-body bg-rose-tall">
          <div className="portal-mini-box">
            <i className="fa-solid fa-circle-check" />
            <strong>Accepted!</strong>
          </div>
          <div className="portal-mini-checks">
            <span>200×230 ok</span>
            <span>34 KB ok</span>
            <span>JPG ok</span>
          </div>
          <span className="portal-mini-kbd">Ctrl+V</span>
          <span className="mini-hover-pause">
            <i className="fa-solid fa-pause" />
          </span>
        </div>
        <span className="clip-filename">portal-accepted.reel</span>
      </button>

      {/* Colorful Related BoomBoomPaste Desk Artifacts & Stickers (no page-wide bulge) */}
      <div className={`hero-sticker sticker-tag-blue ${hoveredReel ? 'sticker-dimmed' : ''}`}>
        <span>HELLO MY RULE IS</span>
        <strong>passport 50kb</strong>
      </div>

      <div className={`hero-sticker sticker-tag-red ${hoveredReel ? 'sticker-dimmed' : ''}`}>
        <span>SIGNATURE PRESET</span>
        <strong>140×60 15kb</strong>
      </div>

      <div className={`hero-sticker sticker-kaomoji-left ${hoveredReel ? 'sticker-dimmed' : ''}`}>
        (⌐■_■)
      </div>

      <div className={`hero-sticker sticker-kaomoji-right ${hoveredReel ? 'sticker-dimmed' : ''}`}>
        {'{ ^_~ }'}
      </div>

      <div className={`hero-sticker sticker-prism ${hoveredReel ? 'sticker-dimmed' : ''}`} title="JPG, PNG, WebP">
        <div className="prism-wheel" />
        <span>jpg · png · webp</span>
      </div>

      <div className={`hero-sticker sticker-sticky-note ${hoveredReel ? 'sticker-dimmed' : ''}`}>
        <i className="fa-solid fa-note-sticky" />
        <span>&ldquo;paste straight into exam portal!&rdquo;</span>
      </div>

      <div className={`hero-sticker sticker-offline ${hoveredReel ? 'sticker-dimmed' : ''}`}>
        <i className="fa-solid fa-shield-halved" /> 0 KB uploaded
      </div>

      <div className={`hero-sticker sticker-gpu ${hoveredReel ? 'sticker-dimmed' : ''}`}>
        <i className="fa-solid fa-microchip" /> Vulkan GPU 4×
      </div>

      <div className={`hero-sticker sticker-polaroid ${hoveredReel ? 'sticker-dimmed' : ''}`}>
        <div className="polaroid-pic">
          <i className="fa-solid fa-user-check" />
        </div>
        <span>200×230 ✓</span>
      </div>

      {/* Centered Hero Wordmark & CTAs */}
      <div className={`hero-core ${hoveredReel ? 'core-dimmed' : ''}`}>
        <h1 className="hero-title">boomboompaste</h1>
        <p className="hero-subtitle">
          drop any image, get exactly what the website wants, and it never leaves your computer.
        </p>

        <div className="hero-ctas">
          <div className="cta-stack">
            <button
              type="button"
              className="glossy-pill-primary"
              onClick={() => toggleDownload('mac')}
            >
              <i className="fa-brands fa-apple" />
              <span>download for mac</span>
            </button>
            <span className="cta-caption">free to run. sonoma 14.2 or higher</span>
          </div>

          <div className="cta-stack">
            <button
              type="button"
              className="glossy-pill-secondary"
              onClick={() => toggleDownload('windows')}
            >
              <svg className="win-quad-icon" viewBox="0 0 16 16" aria-hidden="true">
                <rect x="1" y="1" width="6.5" height="6.5" rx="0.8" fill="#F25022" />
                <rect x="8.5" y="1" width="6.5" height="6.5" rx="0.8" fill="#7FBA00" />
                <rect x="1" y="8.5" width="6.5" height="6.5" rx="0.8" fill="#00A4EF" />
                <rect x="8.5" y="8.5" width="6.5" height="6.5" rx="0.8" fill="#FFB900" />
              </svg>
              <span>download for windows</span>
            </button>
            <span className="cta-caption">free to run. windows 10 or higher</span>
          </div>
        </div>

        {downloadPlatform && (
          <div className="win-build-toast">
            <i className="fa-solid fa-terminal" />
            <span>
              {downloadPlatform === 'mac' ? (
                <>macOS build coming soon — or run from source on Apple Silicon / local GPU.</>
              ) : (
                <>
                  windows build: run <code>just build</code> &amp; <code>just run</code> to launch{' '}
                  <code>BoomBoomPaste.exe</code> locally.
                </>
              )}
            </span>
          </div>
        )}
      </div>

      {/* Centerpiece Interactive Video Showcase (no hover bulge) */}
      <div className="hero-centerpiece-reel" id="showreel">
        <InteractiveVideoPlayer
          title="BoomBoomPaste — Drop. Fix. Paste"
          duration={14}
          wallpaper="cobalt"
          aspect="cinema"
          renderScene={renderHeroReelScene}
        />
      </div>
    </section>
  )
}
