import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './styles/index.css'
import './styles/news.css'
import './styles/games.css'
import './styles/reddit.css'
import './styles/x.css'
import './styles/instagram.css'
import './styles/docs.css'
import App from './App.tsx'
import { watchVideos } from './videos'

watchVideos()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
