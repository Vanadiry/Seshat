export function episodeTypeLabel(type) {
  if (!(type >= 0 && type <= 6)) return "";
  const key = "enum.ep" + type;
  const label = window.wb.t(key);
  return label === key ? "" : label;
}

export function episodeLabel(e) {
  if ((e.type || 0) === 0) {
    return String(Math.floor(e.sort || e.ep || 0)).padStart(2, "0");
  }
  return episodeTypeLabel(e.type || 0);
}

function bySort(a, b) {
  return (a.sort || 0) - (b.sort || 0);
}

function byTypeThenSort(a, b) {
  const ta = a.type || 0;
  const tb = b.type || 0;
  if (ta !== tb) return ta - tb;
  return bySort(a, b);
}

export function mainEpisodes(eps) {
  return eps
    .filter(function (e) {
      return (e.type || 0) === 0;
    })
    .sort(bySort);
}

export function specialEpisodes(eps) {
  return eps
    .filter(function (e) {
      return (e.type || 0) !== 0;
    })
    .sort(byTypeThenSort);
}

export function sortedEpisodes(eps) {
  return eps.slice().sort(byTypeThenSort);
}
