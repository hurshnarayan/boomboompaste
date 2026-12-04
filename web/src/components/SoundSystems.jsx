import { useState } from 'react'

function playSoftAudioCue(variant) {
  try {
    const AudioCtx = window.AudioContext || window.webkitAudioContext
    if (!AudioCtx) return
    const ctx = new AudioCtx()
    const osc = ctx.createOscillator()
    const gain = ctx.createGain()

    const freqMap = {
      drum: 125,
      drumkit: 185,
      speaker: 115,
      subwoofer: 72,
      boombox: 145,
      soundbar: 240,
      turntable: 330,
      amp: 280,
    }
    osc.type =
      variant === 'drum' || variant === 'subwoofer' || variant === 'boombox'
        ? 'sine'
        : 'triangle'
    osc.frequency.setValueAtTime(freqMap[variant] || 180, ctx.currentTime)
    osc.frequency.exponentialRampToValueAtTime(
      variant === 'drumkit' ? 92 : 48,
      ctx.currentTime + 0.18,
    )

    gain.gain.setValueAtTime(0.11, ctx.currentTime)
    gain.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + 0.2)

    osc.connect(gain)
    gain.connect(ctx.destination)
    osc.start()
    osc.stop(ctx.currentTime + 0.21)
    setTimeout(() => ctx.close(), 260)
  } catch {
    // Ignore if audio context is blocked
  }
}

const POP_LABEL = {
  drum: 'BOOM!',
  drumkit: 'BAP!',
  speaker: 'THUMP!',
  subwoofer: 'BASS!',
  boombox: 'DROP!',
  soundbar: 'CHIME!',
  turntable: 'SPIN!',
  amp: 'BOOST!',
}

/**
 * Vibrant, interactive sound-system & moving-drum props scattered across the UI.
 * Hovering animates energetically; clicking triggers a thump ripple + Web Audio beat.
 */
export function MiniSoundSystem({ type = 'speaker', className = '', title }) {
  const [thumping, setThumping] = useState(false)

  const handleThump = (e) => {
    e.stopPropagation()
    setThumping(true)
    playSoftAudioCue(type)
    setTimeout(() => setThumping(false), 420)
  }

  return (
    <span
      role="button"
      tabIndex={0}
      title={title || `${type} — click to play`}
      className={`sound-prop sound-${type} ${thumping ? 'thumping' : ''} ${className}`}
      onClick={handleThump}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault()
          handleThump(e)
        }
      }}
    >
      {thumping && <span className="sound-pop-tag">{POP_LABEL[type] || 'BOOM!'}</span>}

      {type === 'drum' && (
        <span className="drum-unit">
          <span className="drum-sticks">
            <i className="stick-left" />
            <i className="stick-right" />
          </span>
          <span className="drum-shell">
            <span className="drum-rim" />
            <span className="drum-lugs">
              <i />
              <i />
              <i />
            </span>
          </span>
        </span>
      )}

      {type === 'drumkit' && (
        <span className="drumkit-pair">
          <span className="bongo-tom bongo-cyan">
            <span className="bongo-head" />
          </span>
          <span className="bongo-tom bongo-coral">
            <span className="bongo-head" />
          </span>
        </span>
      )}

      {type === 'speaker' && (
        <span className="sp-cabinet">
          <span className="sp-tweeter" />
          <span className="sp-woofer">
            <span className="sp-cone" />
          </span>
        </span>
      )}

      {type === 'soundbar' && (
        <span className="sb-bar">
          <span className="sb-grille" />
          <span className="sb-leds">
            <i />
            <i />
            <i />
            <i />
          </span>
        </span>
      )}

      {type === 'boombox' && (
        <span className="bb-body">
          <span className="bb-handle" />
          <span className="bb-face">
            <span className="bb-cone" />
            <span className="bb-deck">
              <i />
              <i />
            </span>
            <span className="bb-cone" />
          </span>
        </span>
      )}

      {type === 'subwoofer' && (
        <span className="sw-cube">
          <span className="sw-ring">
            <span className="sw-dustcap" />
          </span>
          <span className="sw-port" />
        </span>
      )}

      {type === 'turntable' && (
        <span className="tt-deck">
          <span className="tt-platter">
            <span className="tt-label" />
          </span>
          <span className="tt-arm" />
        </span>
      )}

      {type === 'amp' && (
        <span className="amp-box">
          <span className="amp-dial" />
          <span className="amp-eq">
            <i />
            <i />
            <i />
            <i />
          </span>
        </span>
      )}
    </span>
  )
}
