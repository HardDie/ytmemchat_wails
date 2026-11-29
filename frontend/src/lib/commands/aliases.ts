// splitAliases turns the Aliases field into words.
// Commas and whitespace both separate; blanks are dropped.
export function splitAliases(text: string): string[] {
  return text.split(/[\s,]+/).filter((word) => word !== '')
}

// joinAliases formats saved aliases for the Aliases field.
export function joinAliases(list: string[] | undefined): string {
  return (list ?? []).join(', ')
}
