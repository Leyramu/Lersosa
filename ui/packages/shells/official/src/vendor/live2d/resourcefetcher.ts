let resourceFetcher: typeof fetch | null = null;

export function setLive2DResourceFetcher(fetcher: typeof fetch | null): void {
  resourceFetcher = fetcher;
}

export function fetchLive2DResource(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  return (resourceFetcher ?? fetch)(input, init);
}
