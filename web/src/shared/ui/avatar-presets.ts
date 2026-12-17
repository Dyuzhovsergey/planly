import preset1 from './avatar-presets/preset-1.png'
import preset2 from './avatar-presets/preset-2.png'
import preset3 from './avatar-presets/preset-3.png'
import preset4 from './avatar-presets/preset-4.png'
import preset5 from './avatar-presets/preset-5.png'

export const avatarPresets = [
  { id: 'preset-1', label: 'Зелёный фон, очки', src: preset1 },
  { id: 'preset-2', label: 'Сиреневый фон, борода', src: preset2 },
  { id: 'preset-3', label: 'Розовый фон, длинные волосы', src: preset3 },
  { id: 'preset-4', label: 'Розовый фон, кудри', src: preset4 },
  { id: 'preset-5', label: 'Фиолетовый фон, очки', src: preset5 },
] as const

export function presetForAvatarURL(url?: string) {
  return avatarPresets.find(({ id }) => url === `/api/v1/me/avatar?v=${id}`)
}
