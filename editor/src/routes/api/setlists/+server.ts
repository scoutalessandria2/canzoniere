import { error } from '@sveltejs/kit';
import { slugify } from '#lib/slug.js';
import { listSetlists, setlistExists, writeSetlist } from '#lib/server/setlists.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async () => {
	return Response.json({ setlists: await listSetlists() });
};

// The file name is derived from the title once, here; renaming the title later
// keeps the file, so the reader's links to the setlist keep working.
export const POST: RequestHandler = async ({ request }) => {
	const { title } = await request.json();
	if (typeof title !== 'string' || title.trim() === '') {
		error(400, 'Scrivi il titolo della scaletta.');
	}
	const name = slugify(title);
	if (await setlistExists(name)) {
		error(409, `Esiste già il file «${name}.json»: scegli un altro titolo.`);
	}
	await writeSetlist(name, { title: title.trim(), songs: [] });
	return Response.json({ ok: true, name }, { status: 201 });
};
