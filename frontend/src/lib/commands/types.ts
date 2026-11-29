export type CommandFields = {
  name: string
  // aliases is the editor text, words split by commas or spaces.
  aliases: string
  file: string
  volume: string
  scale: string
}

export type IconName =
  | 'plus'
  | 'reload'
  | 'save'
  | 'export'
  | 'import'
  | 'dice'
  | 'copy'
  | 'close'
  | 'folder'
  | 'play'
  | 'trash'
