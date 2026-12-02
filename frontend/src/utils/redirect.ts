// The ?redirect= value after login comes from the URL, so anyone can put
// anything there. Only accept paths inside THIS site: "/orders" is fine, but
// "//evil.com" or "https://evil.com" would send the user to another site
// right after they typed their password (an "open redirect").
export function safeRedirect(value: string | null): string {
  if (value && value.startsWith('/') && !value.startsWith('//') && !value.startsWith('/\\')) {
    return value
  }
  return '/'
}

// "/login?redirect=<where I am now>", so login can send the user back here.
export function loginUrl(currentPath: string): string {
  return `/login?redirect=${encodeURIComponent(currentPath)}`
}
