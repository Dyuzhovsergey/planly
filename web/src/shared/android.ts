export function isAndroidApp() {
  return (window as Window & { Capacitor?: { getPlatform?: () => string } })
    .Capacitor?.getPlatform?.() === 'android'
}
