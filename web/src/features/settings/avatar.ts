export type AvatarChange = { type: 'preset'; presetId: string } | { type: 'upload'; file: File } | { type: 'delete' }
