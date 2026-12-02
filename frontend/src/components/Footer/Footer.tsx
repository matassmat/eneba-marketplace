// Static footer: link columns only, no logic. Links point to pages that exist.
import { Link } from 'react-router'
import styles from './Footer.module.css'

const COLUMNS = [
  {
    title: 'Shop',
    links: [
      { label: 'All products', to: '/store' },
      { label: 'Games', to: '/store?type=game' },
      { label: 'DLC', to: '/store?type=dlc' },
      { label: 'Gift Cards', to: '/store?type=gift_card' },
    ],
  },
  {
    title: 'Platforms',
    links: [
      { label: 'Steam', to: '/store?platform=Steam' },
      { label: 'Xbox', to: '/store?platform=Xbox+Live' },
      { label: 'PlayStation', to: '/store?platform=PSN' },
      { label: 'GOG', to: '/store?platform=GOG' },
    ],
  },
  {
    title: 'Account',
    links: [
      { label: 'Log in', to: '/login' },
      { label: 'Register', to: '/register' },
      { label: 'My wishlist', to: '/wishlist' },
      { label: 'My orders', to: '/orders' },
      { label: 'Cart', to: '/cart' },
    ],
  },
]

export default function Footer() {
  return (
    <footer className={styles.footer}>
      <div className={`container ${styles.columns}`}>
        {COLUMNS.map((column) => (
          <div key={column.title} className={styles.column}>
            <h3>{column.title}</h3>
            <ul>
              {column.links.map((link) => (
                <li key={link.label}>
                  <Link to={link.to}>{link.label}</Link>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
      {/* The border goes on the inner <p>, so it lines up with the columns
          instead of spanning the container's side padding. */}
      <div className="container">
        <p className={styles.note}>
          Internship homework project inspired by Eneba's design. Not affiliated with Eneba. No real payments.
        </p>
      </div>
    </footer>
  )
}
