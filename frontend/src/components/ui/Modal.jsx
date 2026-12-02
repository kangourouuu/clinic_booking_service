import { useEffect, useId, useRef } from 'react'
import { X } from 'lucide-react'
import { motion, AnimatePresence } from 'framer-motion'
import { FOCUSABLE_SELECTOR, resolveTabTarget } from '../../utils/focus-trap'

const Modal = ({ isOpen, onClose, title, children }) => {
    const titleId = useId()
    const panelRef = useRef(null)

    const onCloseRef = useRef(onClose)
    onCloseRef.current = onClose

    useEffect(() => {
        if (!isOpen) return undefined
        const previouslyFocused = document.activeElement
        const previousOverflow = document.body.style.overflow
        document.body.style.overflow = 'hidden'
        panelRef.current?.focus()
        const onKeyDown = (event) => {
            if (event.key === 'Escape') {
                onCloseRef.current()
                return
            }
            if (event.key !== 'Tab' || !panelRef.current) return
            const focusables = Array.from(panelRef.current.querySelectorAll(FOCUSABLE_SELECTOR))
            const target = resolveTabTarget(focusables, document.activeElement, event.shiftKey)
            if (target) {
                event.preventDefault()
                target.focus()
            } else if (focusables.length === 0) {
                event.preventDefault()
            }
        }
        document.addEventListener('keydown', onKeyDown)
        return () => {
            document.removeEventListener('keydown', onKeyDown)
            document.body.style.overflow = previousOverflow
            previouslyFocused?.focus?.()
        }
    }, [isOpen])

    return (
        <AnimatePresence>
            {isOpen && (
                <motion.div
                    initial={{ opacity: 0 }}
                    animate={{ opacity: 1 }}
                    exit={{ opacity: 0 }}
                    transition={{ duration: 0.2 }}
                    className="fixed inset-0 z-50 flex items-end justify-center bg-[rgb(var(--overlay)/0.6)] sm:items-center sm:p-gutter"
                    onClick={onClose}
                >
                    <motion.div
                        ref={panelRef}
                        role="dialog"
                        aria-modal="true"
                        aria-labelledby={titleId}
                        tabIndex={-1}
                        initial={{ y: 24, opacity: 0 }}
                        animate={{ y: 0, opacity: 1 }}
                        exit={{ y: 24, opacity: 0 }}
                        transition={{ duration: 0.2 }}
                        className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-t-lg bg-surface text-ink shadow-elevation-3 sm:rounded-lg"
                        onClick={(e) => e.stopPropagation()}
                    >
                        <div className="flex items-center justify-between gap-3 border-b border-line p-4">
                            <h3 id={titleId} className="text-lg font-semibold">{title}</h3>
                            <button
                                type="button"
                                onClick={onClose}
                                aria-label="Đóng"
                                className="flex min-h-touch min-w-touch items-center justify-center rounded-md text-ink-muted hover:bg-gray-100 hover:text-ink"
                            >
                                <X className="h-5 w-5" aria-hidden="true" />
                            </button>
                        </div>
                        <div className="p-4">{children}</div>
                    </motion.div>
                </motion.div>
            )}
        </AnimatePresence>
    )
}

export default Modal
