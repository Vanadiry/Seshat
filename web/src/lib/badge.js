export const BADGE_TONES = {
  primary: "bg-pink-solid text-white",
  pink: "bg-pink-bg text-pink",
  dark: "bg-black/60 text-white",
  elo: "bg-elo-bg text-elo-text",
  gold: "bg-tier-gold-bg text-tier-gold",
  blue: "bg-tier-blue-bg text-tier-blue",
  purple: "bg-tier-purple-bg text-tier-purple",
  green: "bg-tier-green-bg text-tier-green",
  muted: "bg-surface-alt text-sub",
  surface: "bg-surface-raised text-sub",
  warn: "bg-warn-bg text-warn",
  wish: "bg-pink-bg text-tier-gold",
  watched: "bg-pink-bg text-tier-green"
};

export function collectionTone(type) {
  return (
    {
      1: "wish",
      2: "watched",
      3: "blue",
      4: "surface",
      5: "warn"
    }[type] || "surface"
  );
}

export function subjectTypeTone(type) {
  return (
    {
      1: "gold",
      2: "blue",
      3: "purple",
      4: "green",
      6: "muted"
    }[type] || "muted"
  );
}

export function subjectTypeLabel(type) {
  if (type !== 1 && type !== 2 && type !== 3 && type !== 4 && type !== 6) {
    return "";
  }
  const key = "enum.subject" + type;
  const label = window.wb.t(key);
  return label === key ? "" : label;
}
