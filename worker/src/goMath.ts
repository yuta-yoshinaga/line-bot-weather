export function roundGo(value: number): number {
  const result = Math.sign(value) * Math.round(Math.abs(value));
  return Object.is(result, -0) ? 0 : result;
}
