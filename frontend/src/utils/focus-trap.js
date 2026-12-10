export const FOCUSABLE_SELECTOR = 'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'

export const resolveTabTarget = (focusables, active, shiftKey) => {
    if (focusables.length === 0) return null
    const first = focusables[0]
    const last = focusables[focusables.length - 1]
    const index = focusables.indexOf(active)
    if (index === -1) return shiftKey ? last : first
    if (shiftKey && active === first) return last
    if (!shiftKey && active === last) return first
    return null
}
