const spaceRunes =
  "\u0009\u000a\u000b\u000c\u000d\u0020\u0085\u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000";
const hanPattern = /^\p{Script=Han}$/u;

export function newReplacer(...pairs: string[]): (text: string) => string {
  return (text) => {
    let result = "";
    for (let index = 0; index < text.length; ) {
      let matched = false;
      for (let pair = 0; pair < pairs.length; pair += 2) {
        const oldValue = pairs[pair];
        const newValue = pairs[pair + 1];
        if (oldValue !== undefined && newValue !== undefined && text.startsWith(oldValue, index)) {
          result += newValue;
          index += oldValue.length;
          matched = true;
          break;
        }
      }
      if (!matched) {
        const rune = String.fromCodePoint(text.codePointAt(index) ?? 0);
        result += rune;
        index += rune.length;
      }
    }
    return result;
  };
}

export function isSpace(rune: string): boolean {
  return Array.from(rune).length === 1 && spaceRunes.includes(rune);
}

export function trimSpace(text: string): string {
  const runes = Array.from(text);
  let start = 0;
  let end = runes.length;
  while (start < end && isSpace(runes[start] ?? "")) start += 1;
  while (end > start && isSpace(runes[end - 1] ?? "")) end -= 1;
  return runes.slice(start, end).join("");
}

export function trimLeft(text: string, cutset: string): string {
  const cut = new Set(Array.from(cutset));
  const runes = Array.from(text);
  let start = 0;
  while (start < runes.length && cut.has(runes[start] ?? "")) start += 1;
  return runes.slice(start).join("");
}

export function trimRight(text: string, cutset: string): string {
  const cut = new Set(Array.from(cutset));
  const runes = Array.from(text);
  let end = runes.length;
  while (end > 0 && cut.has(runes[end - 1] ?? "")) end -= 1;
  return runes.slice(0, end).join("");
}

export function isHan(rune: string): boolean {
  return hanPattern.test(rune);
}
