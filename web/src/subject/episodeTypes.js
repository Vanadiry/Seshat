export const EP_TYPE_META = {
  0: {
    bg: "var(--c-surface-alt)",
    color: "var(--c-sub)",
    gap: "0.25rem",
    size: "0.75rem"
  },
  1: {
    bg: "var(--c-tier-gold-bg)",
    color: "var(--c-tier-gold)",
    gap: "0.375rem",
    size: "0.875rem"
  },
  2: {
    bg: "var(--c-tier-blue-bg)",
    color: "var(--c-tier-blue)",
    gap: "0.375rem",
    size: "0.875rem"
  },
  3: {
    bg: "var(--c-tier-purple-bg)",
    color: "var(--c-tier-purple)",
    gap: "0.375rem",
    size: "0.875rem"
  },
  4: {
    bg: "var(--c-tier-green-bg)",
    color: "var(--c-tier-green)",
    gap: "0.25rem",
    size: "0.75rem"
  },
  5: {
    bg: "var(--c-pink-bg)",
    color: "var(--c-pink)",
    gap: "0.125rem",
    size: "0.625rem"
  },
  6: {
    bg: "var(--c-surface-alt)",
    color: "var(--c-sub)",
    gap: "0.25rem",
    size: "0.75rem"
  }
};

export function epTypeMeta(type) {
  return EP_TYPE_META[type] || EP_TYPE_META[0];
}
