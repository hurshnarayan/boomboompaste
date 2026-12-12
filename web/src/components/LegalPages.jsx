import '../legal.css'

const SUPPORT_EMAIL = 'harsh.narayan@protonmail.com'
const UPDATED_AT = 'December 12, 2026'
const CURRENT_YEAR = new Date().getFullYear()

const POLICY_LINKS = [
  { href: '/pricing/', label: 'pricing' },
  { href: '/terms/', label: 'terms' },
  { href: '/privacy/', label: 'privacy' },
  { href: '/refunds/', label: 'refunds' },
  { href: '/contact/', label: 'contact' },
]

function PolicySection({ title, children }) {
  return (
    <section className="legal-section">
      <h2>{title}</h2>
      {children}
    </section>
  )
}

function PricingPage() {
  return (
    <>
      <div className="legal-plan-grid">
        <article className="legal-plan-card">
          <span className="legal-plan-kicker">annual · auto-renews</span>
          <h2>Pro</h2>
          <p className="legal-price">
            $15 <span>/ year</span>
          </p>
          <p className="legal-plan-note">Cancel before the next annual renewal.</p>
          <ul>
            <li>4× GPU Upscayl</li>
            <li>Batch Queue and A4 Stitch</li>
            <li>1 device maximum</li>
          </ul>
        </article>
        <article className="legal-plan-card legal-plan-card-accent">
          <span className="legal-plan-kicker">one-time · no renewal</span>
          <h2>Pro Lifetime</h2>
          <p className="legal-price">
            $50 <span>once</span>
          </p>
          <p className="legal-plan-note">A single purchase for the lifetime plan.</p>
          <ul>
            <li>4× GPU Upscayl</li>
            <li>Batch Queue and A4 Stitch</li>
            <li>1 device maximum</li>
          </ul>
        </article>
      </div>
      <PolicySection title="Prices and checkout">
        <p>
          Prices are listed in US dollars. Dodo Payments checkout shows the payment methods,
          currency, and final amount available for your region before you confirm payment. Any
          applicable taxes will be shown at checkout.
        </p>
        <p>
          Annual Pro renews automatically each year unless you cancel before the next renewal.
          Pro Lifetime is a one-time purchase with no recurring charge. Payments are processed
          through Dodo Payments.
        </p>
      </PolicySection>
    </>
  )
}

function TermsPage() {
  return (
    <>
      <PolicySection title="1. Seller and product">
        <p>
          Sizzie is the public business and product name for this desktop image-processing
          software. Sizzie operates from India. For support, contact{' '}
          <a className="legal-inline-link" href={`mailto:${SUPPORT_EMAIL}`}>
            {SUPPORT_EMAIL}
          </a>
          .
        </p>
      </PolicySection>
      <PolicySection title="2. License and plans">
        <p>
          Pro is an annual plan priced at $15 per year and renews automatically unless canceled
          before renewal. Pro Lifetime costs $50 as a one-time purchase and does not renew. Each
          plan is limited to one device. A paid license is for use of Sizzie software; it does not
          transfer ownership of the software.
        </p>
      </PolicySection>
      <PolicySection title="3. Payment">
        <p>
          Payments are processed by Dodo Payments. Prices are listed in US dollars; checkout shows
          the currency, total, and payment methods available for your region before you confirm.
          Applicable taxes, if any, are shown at checkout.
        </p>
      </PolicySection>
      <PolicySection title="4. Using Sizzie">
        <p>
          You are responsible for having the rights and permissions needed to process images you
          select. Image processing happens on your device. Sizzie can check output settings, but
          cannot guarantee that a third-party website or organization will accept a particular
          image.
        </p>
      </PolicySection>
      <PolicySection title="5. Refunds and support">
        <p>
          The refund process is described in the{' '}
          <a className="legal-inline-link" href="/refunds/">
            Refund and Cancellation Policy
          </a>
          . For questions, contact{' '}
          <a className="legal-inline-link" href={`mailto:${SUPPORT_EMAIL}`}>
            {SUPPORT_EMAIL}
          </a>
          .
        </p>
      </PolicySection>
      <PolicySection title="6. Governing law">
        <p>
          These terms are governed by the laws of India, subject to any mandatory consumer
          protections that apply to you.
        </p>
      </PolicySection>
    </>
  )
}

function PrivacyPage() {
  return (
    <>
      <PolicySection title="Images and local processing">
        <p>
          Sizzie processes selected images on your device. The image-processing workflow does not
          upload your image files to Sizzie. Images remain under your control on your computer.
        </p>
      </PolicySection>
      <PolicySection title="Account and purchase information">
        <p>
          The desktop app stores account, plan, license, and invoice-summary information locally on
          your device. If you start a purchase, the checkout provider Dodo Payments receives the
          information you enter there, such as contact and payment details. Sizzie checks payment
          status and stores the resulting plan and transaction summary locally; Sizzie does not
          receive or store your full card details.
        </p>
        <p>
          Dodo Payments handles its own processing and retention of payment information under its
          privacy terms. Contact Dodo for information about data held directly by that provider.
        </p>
      </PolicySection>
      <PolicySection title="Website and third parties">
        <p>
          This marketing site currently loads typefaces from Google Fonts. Loading those fonts can
          send ordinary connection information, such as your IP address and browser request, to
          Google. The site source currently contains no analytics or advertising tracker
          integration.
        </p>
      </PolicySection>
      <PolicySection title="Your choices">
        <p>
          You can remove locally stored account and license data using the account controls in the
          app. For privacy questions about Sizzie, email{' '}
          <a className="legal-inline-link" href={`mailto:${SUPPORT_EMAIL}`}>
            {SUPPORT_EMAIL}
          </a>
          . To request information held by Dodo Payments, contact Dodo directly.
        </p>
      </PolicySection>
      <PolicySection title="Policy updates">
        <p>
          We may update this policy when our practices change. The updated date at the top of this
          page indicates the latest revision.
        </p>
      </PolicySection>
    </>
  )
}

function RefundsPage() {
  return (
    <>
      <PolicySection title="Refund requests">
        <p>
          You may request a refund within 14 calendar days of a purchase or annual renewal charge
          by emailing support. Requests are reviewed individually.
        </p>
      </PolicySection>
      <PolicySection title="How to request a refund">
        <p>
          Email{' '}
          <a className="legal-inline-link" href={`mailto:${SUPPORT_EMAIL}`}>
            {SUPPORT_EMAIL}
          </a>{' '}
          with the purchase email and Dodo order or payment reference, if available. Do not send
          full payment-card details. We will review the request and, if approved, submit the refund
          through the payment provider. Processing time depends on the provider and payment method.
        </p>
      </PolicySection>
      <PolicySection title="Annual plans and cancellations">
        <p>
          Pro renews automatically each year. To cancel, contact support before the next renewal;
          access continues through the current paid period. Pro Lifetime is a one-time purchase and
          has no recurring charge. If a refund is issued, stop using the refunded paid entitlement.
        </p>
      </PolicySection>
      <PolicySection title="Legal rights">
        <p>
          Nothing in this policy limits consumer rights that cannot be excluded under applicable
          law.
        </p>
      </PolicySection>
    </>
  )
}

function ContactPage() {
  return (
    <>
      <div className="legal-contact-card">
        <span className="legal-plan-kicker">customer support</span>
        <h2>talk to Sizzie</h2>
        <a className="legal-contact-email" href={`mailto:${SUPPORT_EMAIL}`}>
          {SUPPORT_EMAIL}
        </a>
        <p>
          Use this address for product questions, accessibility issues, privacy requests, and
          billing or refund questions. For a payment question, include the purchase email and
          Dodo order or payment reference if you have it. Never email full card details.
        </p>
      </div>
      <PolicySection title="Seller information">
        <p>
          Sizzie is the public business name for the software and operates from India. For
          product, privacy, billing, or refund questions, email{' '}
          <a className="legal-inline-link" href={`mailto:${SUPPORT_EMAIL}`}>
            {SUPPORT_EMAIL}
          </a>
          .
        </p>
      </PolicySection>
    </>
  )
}

const PAGES = {
  pricing: {
    label: 'pricing',
    title: 'Plans for your local image studio.',
    intro: 'Choose the plan that fits your workflow.',
    content: <PricingPage />,
  },
  terms: {
    label: 'terms of service',
    title: 'Terms of Service',
    intro: 'The rules for using Sizzie and any paid plan.',
    content: <TermsPage />,
  },
  privacy: {
    label: 'privacy policy',
    title: 'Your images stay on your device.',
    intro: 'How Sizzie handles local image processing, purchase details, and this website.',
    content: <PrivacyPage />,
  },
  refunds: {
    label: 'refund and cancellation policy',
    title: 'Refunds and cancellations',
    intro: 'How to request a refund or cancel an annual plan.',
    content: <RefundsPage />,
  },
  contact: {
    label: 'contact',
    title: 'We’re here to help.',
    intro: 'Reach Sizzie support about the app, privacy, or a payment.',
    content: <ContactPage />,
  },
}

export default function LegalPages({ page }) {
  const current = PAGES[page]

  if (!current) return null

  return (
    <div className="legal-shell">
      <header className="legal-header">
        <a className="legal-brand" href="/" aria-label="Sizzie home">
          <span className="legal-brand-mark">S</span>
          <span>Sizzie</span>
        </a>
        <nav className="legal-nav" aria-label="Legal and product pages">
          {POLICY_LINKS.map((link) => (
            <a
              key={link.href}
              href={link.href}
              aria-current={page === link.href.split('/')[1] ? 'page' : undefined}
            >
              {link.label}
            </a>
          ))}
        </nav>
      </header>

      <main className="legal-main">
        <div className="legal-hero">
          <span className="legal-eyebrow">
            <span className="legal-status-dot" />
            {current.label} · updated {UPDATED_AT}
          </span>
          <h1>{current.title}</h1>
          <p>{current.intro}</p>
        </div>

        <article className="legal-document">{current.content}</article>
      </main>

      <footer className="legal-footer">
        <span>© {CURRENT_YEAR} Sizzie</span>
        <nav aria-label="Legal pages">
          {POLICY_LINKS.map((link) => (
            <a key={link.href} href={link.href}>
              {link.label}
            </a>
          ))}
        </nav>
      </footer>
    </div>
  )
}
