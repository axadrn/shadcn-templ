import * as Lucide from "lucide-react"

// The create sources pick the icon library by name through a dynamic import
// only the Next build resolves. The examples show lucide, the default.
export function IconPlaceholder({ lucide, tabler, hugeicons, phosphor, remixicon, ...props }: any) {
  const Icon = (Lucide as any)[lucide]
  return Icon ? <Icon {...props} /> : null
}
