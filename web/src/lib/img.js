export function imgFallback(params) {
  return function (node) {
    window.attachImgFallback(node, params.kind, params.id, params.size);
    if (node.complete && node.naturalWidth === 0 && node.onerror) {
      node.onerror();
    }
  };
}
