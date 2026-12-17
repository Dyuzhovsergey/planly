import { useState } from 'react'
import { presetForAvatarURL } from './avatar-presets'

export function UserAvatar({ name, src, className = 'size-9' }: { name: string; src?: string; className?: string }) {
  const [failedURL, setFailedURL] = useState<string>()
  const imageURL = presetForAvatarURL(src)?.src ?? src
  return <span aria-hidden="true" className={`grid shrink-0 place-items-center overflow-hidden rounded-full bg-[var(--color-surface-muted)] text-[var(--color-accent-strong)] ${className}`}>
    {imageURL && imageURL !== failedURL ? <img className="size-full object-cover" src={imageURL} alt="" onError={() => setFailedURL(imageURL)} /> : Array.from(name)[0]?.toLocaleUpperCase('ru')}
  </span>
}
