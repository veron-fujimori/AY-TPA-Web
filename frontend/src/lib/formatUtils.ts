
export function formatCount(num: number): string {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1).replace(/\.0$/, "") + "M";
  }
  if (num >= 1000) {
    return (num / 1000).toFixed(1).replace(/\.0$/, "") + "K";
  }
  return num.toString();
}


export function formatRichText(content: string): string {
  content = content.replace(
    /@(\w+)/g,
    "<a href=\"/profile/$1\" class=\"mention\">@$1</a>"
  );

  content = content.replace(
    /#(\w+)(?=\s|$)/g,
    "<span class=\"hashtag\" data-tag=\"$1\" onclick=\"window.dispatchEvent(new CustomEvent('hashtagClick', {detail: '$1'}))\">#$1</span>"
  );

  return content;
}


export function formatContentWithRichText(content: string): string {

  const escaped = content
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#039;");


  return formatRichText(escaped);
}
