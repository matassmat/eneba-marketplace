// A simple page with a title and a sentence: used for the 404 page.
import { Link } from 'react-router'
import { usePageTitle } from '../../utils/usePageTitle.ts'
import styles from './MessagePage.module.css'

export default function MessagePage({ title, text }: { title: string; text: string }) {
  usePageTitle(title)
  return (
    <div className={`container ${styles.page}`}>
      <h1>{title}</h1>
      <p>{text}</p>
      <Link to="/store" className="btn-primary">
        Go to store
      </Link>
    </div>
  )
}
