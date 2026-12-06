import { error } from '@sveltejs/kit';
import { listSongbooks, songbookExists, writeSongbook } from '#lib/server/songbooks.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async () => {
	return Response.json({ songbooks: await listSongbooks() });
};

export const POST: RequestHandler = async ({ request }) => {
	const { name, entries } = await request.json();
	if (typeof name !== 'string' || !/^[\w-]+$/.test(name)) {
		error(400, 'Nome non valido: usa solo lettere senza accenti, numeri, spazi, trattini (-) e trattini bassi (_).');
	}
	if (await songbookExists(name)) {
		error(409, `Esiste già un canzoniere «${name}».`);
	}
	await writeSongbook(name, Array.isArray(entries) ? entries : []);
	return Response.json({ ok: true, name }, { status: 201 });
};
