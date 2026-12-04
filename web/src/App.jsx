import TopBar from './components/TopBar'
import HeroSection from './components/HeroSection'
import FeatureWalkthroughs from './components/FeatureWalkthroughs'
import ManifestoAndFaq from './components/ManifestoAndFaq'
import FooterMatrix from './components/FooterMatrix'

export default function App() {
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
