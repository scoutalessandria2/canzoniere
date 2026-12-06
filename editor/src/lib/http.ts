// The reason SvelteKit's error() puts in a failed response, which answers JSON.
export async function responseError(res: Response): Promise<string> {
	const body = (await res.json().catch(() => ({}))) as { message?: string };
	return body.message ?? `errore ${res.status}`;
}
