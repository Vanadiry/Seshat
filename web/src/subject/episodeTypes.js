export const EP_TYPE_META = {
  0: {
    bg: "var(--wb-surface-alt)",
    color: "var(--wb-sub)",
    gap: "0.25rem",
    size: "0.75rem"
  },
  1: {
    bg: "var(--wb-tier-gold-bg)",
    color: "var(--wb-tier-gold)",
    gap: "0.375rem",
    size: "0.875rem"
  },
  2: {
    bg: "var(--wb-tier-blue-bg)",
    color: "var(--wb-tier-blue)",
    gap: "0.375rem",
    size: "0.875rem"
  },
  3: {
    bg: "var(--wb-tier-purple-bg)",
    color: "var(--wb-tier-purple)",
    gap: "0.375rem",
    size: "0.875rem"
  },
  4: {
    bg: "var(--wb-tier-green-bg)",
    color: "var(--wb-tier-green)",
    gap: "0.25rem",
    size: "0.75rem"
  },
  5: {
    bg: "var(--wb-primary-bg)",
    color: "var(--wb-primary)",
    gap: "0.125rem",
    size: "0.625rem"
  },
  6: {
    bg: "var(--wb-surface-alt)",
    color: "var(--wb-sub)",
    gap: "0.25rem",
    size: "0.75rem"
  }
};

export function epTypeMeta(type) {
  return EP_TYPE_META[type] || EP_TYPE_META[0];
}
