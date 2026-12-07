export function postVisitor(path: `/demo/${string}`, generation: string, signal: AbortSignal, tick?: number): Promise<Response> {
  return fetch(path, {
    method: "POST", credentials: "same-origin", cache: "no-store", redirect: "error", signal,
    headers: { "Content-Type": "application/json", "X-FleetOps-Demo": "1", "X-FleetOps-Generation": generation, ...(tick === undefined ? {} : { "X-FleetOps-Tick": String(tick) }) },
    body: "{}",
  });
}
