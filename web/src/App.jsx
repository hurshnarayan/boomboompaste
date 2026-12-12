import TopBar from './components/TopBar'
import HeroSection from './components/HeroSection'
import FeatureWalkthroughs from './components/FeatureWalkthroughs'
import ManifestoAndFaq from './components/ManifestoAndFaq'
import FooterMatrix from './components/FooterMatrix'
import LegalPages from './components/LegalPages'

export default function App() {
  const page = window.location.pathname.replace(/\/+$/, '') || '/'
  const legalPage = {
    '/pricing': 'pricing',
    '/terms': 'terms',
    '/privacy': 'privacy',
    '/refunds': 'refunds',
    '/contact': 'contact',
  }[page]

  if (legalPage) return <LegalPages page={legalPage} />

  return (
    <div className="page-shell">
      <TopBar />

      <main className="page-main">
        <HeroSection />

        <div className="dashed-rule" />

        <FeatureWalkthroughs />

        <ManifestoAndFaq />
      </main>

      <FooterMatrix />
    </div>
  )
}
