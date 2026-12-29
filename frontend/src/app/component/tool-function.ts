export function findMenuItem(roleData: any, name: string, path: string) {
  if (!Array.isArray(roleData)) return null
  for (const role of roleData) {
    const found = role?.menuLists?.find((menu: any) =>
      menu?.name?.toLowerCase() === name.toLowerCase() &&
      menu?.path?.toLowerCase()?.includes(path.toLowerCase())
    )
    if (found) {
      return found
    }
  }
  return null
}
export function findMenuItemByPath(roleData: any, path: string) {
  if (!Array.isArray(roleData)) return null
  for (const role of roleData) {
    const found = role?.menuLists?.find((menu: any) =>
      menu?.path?.toLowerCase()?.includes(path.toLowerCase())
    )
    if (found) {
      return found
    }
  }
}