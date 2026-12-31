export type QueryValues = Map<string, string[]>;
const hex = /^[0-9A-Fa-f]{2}$/u;
export function parseQuery(query: string): QueryValues | undefined {
  const values: QueryValues = new Map();
  if (query === "") return values;
  for (const part of query.split("&")) {
    if (part.includes(";")) return undefined;
    if (part === "") continue;
    const at = part.indexOf("=");
    const rawKey = at < 0 ? part : part.slice(0, at);
    const rawValue = at < 0 ? "" : part.slice(at + 1);
    const key = queryUnescape(rawKey);
    const value = queryUnescape(rawValue);
    if (key === undefined || value === undefined) return undefined;
    values.set(key, [...(values.get(key) ?? []), value]);
  }
  return values;
}
function queryUnescape(value: string): string | undefined {
  const bytes: number[] = [];
  for (let i = 0; i < value.length; i += 1) {
    const ch = value[i] ?? "";
    if (ch === "+") bytes.push(32);
    else if (ch === "%") {
      const code = value.slice(i + 1, i + 3);
      if (code.length !== 2 || !hex.test(code)) return undefined;
      bytes.push(Number.parseInt(code, 16));
      i += 2;
    } else {
      const encoded = new TextEncoder().encode(ch);
      bytes.push(...encoded);
    }
  }
  return new TextDecoder().decode(new Uint8Array(bytes));
}
export function encode(values: QueryValues): string {
  const pairs: string[] = [];
  for (const key of [...values.keys()].sort(compareCodePoints))
    for (const value of values.get(key) ?? []) pairs.push(`${queryEscape(key)}=${queryEscape(value)}`);
  return pairs.join("&");
}
function compareCodePoints(a: string, b: string): number {
  const left = Array.from(a, (rune) => rune.codePointAt(0) ?? 0);
  const right = Array.from(b, (rune) => rune.codePointAt(0) ?? 0);
  for (let index = 0; index < Math.min(left.length, right.length); index += 1) {
    const leftCode = left[index] ?? 0;
    const rightCode = right[index] ?? 0;
    if (leftCode !== rightCode) return leftCode < rightCode ? -1 : 1;
  }
  return left.length < right.length ? -1 : left.length > right.length ? 1 : 0;
}
function queryEscape(value: string): string {
  return encodeURIComponent(value)
    .replace(/[!'()*]/gu, (char) => `%${char.charCodeAt(0).toString(16).toUpperCase()}`)
    .replace(/%20/gu, "+");
}
export function set(values: QueryValues, key: string, value: string): void {
  values.set(key, [value]);
}
export function get(values: QueryValues, key: string): string {
  return values.get(key)?.[0] ?? "";
}
