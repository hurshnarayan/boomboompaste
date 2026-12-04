import { useState } from 'react'
import InteractiveVideoPlayer from './InteractiveVideoPlayer'
import { MiniSoundSystem } from './SoundSystems'
import skateBeforeImg from '../assets/skate-before.jpg'
import skateAfterImg from '../assets/skate-after.jpg'

function renderWorkflowScene({ time }) {
  // 0..4: paste/rule, 4..8: instant process, 8..12: paste into portal
  const presets = ['200x230 20-50kb jpg', '140x60 10-20kb jpg', '512x512 <=200kb webp']
  const presetIdx = Math.min(2, Math.floor(time / 4))
  const currentRule = presets[presetIdx]
  const localT = time % 4
  const done = localT >= 2.0

  return (
    <div className="wf-scene">
      <div className="wf-card">
        <div className="wf-card-top">
          <span className="wf-badge-pill">
            <i className="fa-solid fa-keyboard" /> 1-line rule
          </span>
          <span className="wf-preset-tag">
            {presetIdx === 0 ? 'Govt Photo' : presetIdx === 1 ? 'Signature' : 'Web Avatar'}
          </span>
        </div>

        <div className="wf-input-sim">
          <i className="fa-solid fa-angle-right" />
          <code>{currentRule}</code>
          <span className={`wf-enter-key ${localT >= 1.3 && localT < 1.9 ? 'hit' : ''}`}>
            Enter ↵
          </span>
        </div>

        <div className="wf-output-strip">
          {!done ? (
            <span className="wf-working">
              <i className="fa-solid fa-spinner fa-spin" /> sizing &amp; targeting KB range...
            </span>
          ) : (
            <div className="wf-checks">
              <span className="wf-ok">
                <i className="fa-solid fa-circle-check" />{' '}
                {presetIdx === 0 ? '200×230 ok' : presetIdx === 1 ? '140×60 ok' : '512×512 ok'}
              </span>
              <span className="wf-ok">
                <i className="fa-solid fa-circle-check" />{' '}
                {presetIdx === 0 ? '34 KB ok' : presetIdx === 1 ? '14 KB ok' : '118 KB ok'}
              </span>
              <span className="wf-copied">
                <i className="fa-solid fa-clipboard-check" /> copied!
              </span>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}

function renderUpscaylScene({ time, compareMode }) {
  const sweep = ((time % 6) / 6) * 100
  const showUpscayl = compareMode === 'split' ? sweep : compareMode === 'upscayl' ? 100 : 0

  return (
    <div className="up-scene">
      <div className="up-stage-box">
        <div className="up-layer up-bad">
          <img
            src={skateBeforeImg}
            alt="Blurry standard resize"
            className="up-photo-img"
            draggable={false}
          />
          <span className="up-tag bad">before · blurry</span>
        </div>

        <div
          className="up-layer up-good"
          style={{ clipPath: `inset(0 0 0 ${100 - showUpscayl}%)` }}
        >
          <img
            src={skateAfterImg}
            alt="Crisp Upscayl result"
            className="up-photo-img"
            draggable={false}
          />
          <span className="up-tag good">
            <i className="fa-solid fa-wand-magic-sparkles" /> after · upscayl 4× clear
          </span>
        </div>

        {compareMode === 'split' && (
          <div className="up-laser-line" style={{ left: `${100 - sweep}%` }}>
            <span>GPU</span>
          </div>
        )}
      </div>

      <div className="up-pipeline-pills">
        <span>1. Real-ESRGAN 4×</span>
        <i className="fa-solid fa-arrow-right" />
        <span>2. Smart Crop</span>
        <i className="fa-solid fa-arrow-right" />
        <span>3. Catmull-Rom</span>
      </div>
    </div>
  )
}

function renderPrivacyScene({ time }) {
  const step = Math.floor((time / 10) * 4) // 0..3
  const passes = [
    { q: 'Q = 92', kb: '68.4 KB', ok: false },
    { q: 'Q = 76', kb: '51.2 KB', ok: false },
    { q: 'Q = 64', kb: '34.2 KB', ok: true },
  ]

  return (
    <div className="pr-scene">
      <div className="pr-network-bar">
        <span className="pr-net-badge">
          <i className="fa-solid fa-wifi" /> network uploads: <strong>0 requests · 0 B</strong>
        </span>
        <span className="pr-local-badge">
          <i className="fa-solid fa-microchip" /> local memory only
        </span>
      </div>

      <div className="pr-compress-list">
        {passes.map((p, idx) => {
          const active = idx <= step
          return (
            <div
              key={p.q}
              className={`pr-pass-row ${active ? 'shown' : ''} ${p.ok && active ? 'winner' : ''}`}
            >
              <code>{p.q}</code>
              <span className="pr-bar-track">
                <span
                  className="pr-bar-fill"
                  style={{ width: active ? `${(Number.parseFloat(p.kb) / 80) * 100}%` : '0%' }}
                />
              </span>
              <strong>{p.kb}</strong>
              <i
                className={
                  p.ok
                    ? 'fa-solid fa-circle-check'
                    : 'fa-solid fa-arrow-down'
                }
              />
            </div>
          )
        })}
      </div>

      <div className={`pr-clip-toast ${step >= 3 ? 'visible' : ''}`}>
        <i className="fa-solid fa-clipboard-check" />
        <span>34.2 KB JPG verified &amp; copied to Windows clipboard</span>
      </div>
    </div>
  )
}

export default function FeatureWalkthroughs() {
  const [upscaylMode, setUpscaylMode] = useState('split')

  return (
    <section className="walkthroughs-section" id="walkthroughs">
      {/* Row 1: One-Line Rule & Instant Clipboard Paste */}
      <div className="wt-row" id="walkthrough-rule">
        <div className="wt-copy-col">
          <div className="wt-signal-row">
            <div className="signal-bars" aria-hidden="true">
              <span />
              <span />
              <span />
              <span />
              <span />
              <span />
              <span />
              <span />
            </div>
            <MiniSoundSystem type="drum" title="Moving Snare Drum — click for boom!" />
            <MiniSoundSystem type="soundbar" title="Soundbar — click for sound" />
          </div>

          <div className="callout-bubbles">
            <div className="bubble-command">
              <i className="fa-solid fa-terminal" />
              <span>200x230 20-50kb jpg</span>
            </div>
            <div className="bubble-reply">
              <i className="fa-solid fa-circle-check" />
              <span>34.2 KB copied — hit Ctrl+V!</span>
            </div>
          </div>

          <h2>finally skip the resizer websites</h2>
          <p>
            the usual way means hunting for an ad-filled site, uploading your photo, guessing quality sliders, downloading, and still getting rejected. with boomboompaste, paste your image, type one line, and press enter — the finished file lands straight on your clipboard.
          </p>
        </div>

        <div className="wt-video-col">
          <InteractiveVideoPlayer
            title="One-Line Rules & Presets"
            filename="one-line-workflow.reel"
            duration={12}
            wallpaper="sky"
            chapters={[
              {
                at: 0,
                label: 'govt photo',
                note: 'Parses "200x230 20-50kb jpg" and hits 34 KB automatically.',
              },
              {
                at: 4,
                label: 'signature',
                note: 'Handles wide aspect ratios like 140x60 10-20kb jpg cleanly.',
              },
              {
                at: 8,
                label: 'web avatar',
                note: 'Supports <=200kb WebP or PNG rules with one line.',
              },
            ]}
            renderScene={renderWorkflowScene}
          />
        </div>
      </div>

      {/* Row 2: The Upscayl Step (Alternating layout) */}
      <div className="wt-row reverse" id="walkthrough-upscayl">
        <div className="wt-video-col">
          <div className="wt-inline-switcher">
            <span>interactive mode:</span>
            {[
              { id: 'split', label: 'auto gpu sweep' },
              { id: 'upscayl', label: 'upscayl first' },
              { id: 'blurry', label: 'standard shrink' },
            ].map((m) => (
              <button
                key={m.id}
                type="button"
                className={upscaylMode === m.id ? 'active' : ''}
                onClick={() => setUpscaylMode(m.id)}
              >
                {m.label}
              </button>
            ))}
          </div>

          <InteractiveVideoPlayer
            title="Upscayl First, Shrink Second"
            filename="upscayl-4x-gpu.reel"
            duration={12}
            wallpaper="emerald"
            chapters={[
              {
                at: 0,
                label: 'real-esrgan 4x',
                note: 'Runs locally on your Vulkan GPU to sharpen blurry crops before resizing.',
              },
              {
                at: 6,
                label: 'catmull-rom',
                note: 'Downsamples cleanly to exact pixel dimensions with crisp edges.',
              },
            ]}
            renderScene={(props) => renderUpscaylScene({ ...props, compareMode: upscaylMode })}
          />
        </div>

        <div className="wt-copy-col">
          <div className="wt-signal-row">
            <div className="signal-bars cobalt" aria-hidden="true">
              <span />
              <span />
              <span />
              <span />
              <span />
              <span />
              <span />
              <span />
            </div>
            <MiniSoundSystem type="drumkit" title="Moving Bongos — click for beat!" />
            <MiniSoundSystem type="subwoofer" title="Subwoofer — click for bass" />
          </div>

          <div className="callout-bubbles">
            <div className="bubble-command">
              <i className="fa-solid fa-wand-magic-sparkles" />
              <span>enlarge &amp; sharpen on local gpu</span>
            </div>
            <div className="bubble-reply amber">
              <i className="fa-solid fa-bolt" />
              <span>zero blurry passport rejections</span>
            </div>
          </div>

          <h2>upscayl first, then shrink</h2>
          <p>
            normal resizers squeeze a low-res photo and accept the mushy pixels. boomboompaste runs upscayl (real-esrgan) on your graphics card first, then crops and compresses — so a tiny 34 KB file still looks razor sharp.
          </p>
        </div>
      </div>

      {/* Row 3: Local Verification & Zero Uploads */}
      <div className="wt-row" id="walkthrough-privacy">
        <div className="wt-copy-col">
          <div className="wt-signal-row">
            <div className="signal-bars emerald" aria-hidden="true">
              <span />
              <span />
              <span />
              <span />
              <span />
              <span />
              <span />
              <span />
            </div>
            <MiniSoundSystem type="amp" title="Desktop Amp — click for tone" />
          </div>

          <div className="callout-bubbles">
            <div className="bubble-command">
              <i className="fa-solid fa-shield-halved" />
              <span>0 bytes sent to any server</span>
            </div>
            <div className="bubble-reply">
              <i className="fa-solid fa-lock" />
              <span>verified on disk · free forever</span>
            </div>
          </div>

          <h2>double-checked before you paste</h2>
          <p>
            boomboompaste targets your exact KB window, checks output dimensions and format, and prints clear confirmation like &ldquo;200×230 ok, 34 KB ok&rdquo;. personal ids, signatures, and photos stay on your pc from start to finish.
          </p>
        </div>

        <div className="wt-video-col">
          <InteractiveVideoPlayer
            title="Zero-Upload KB Compression"
            filename="zero-upload-verify.reel"
            duration={10}
            wallpaper="slate"
            chapters={[
              {
                at: 0,
                label: 'target kb',
                note: 'Adjusts JPEG/WebP compression locally until file size lands cleanly inside your range.',
              },
              {
                at: 5,
                label: 'verify & copy',
                note: 'Checks dimensions, KB bounds, and format — then copies straight to clipboard.',
              },
            ]}
            renderScene={renderPrivacyScene}
          />
        </div>
      </div>
    </section>
  )
}
