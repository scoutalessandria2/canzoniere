import { error } from '@sveltejs/kit';
import {
	readSongbook,
	writeSongbook,
	deleteSongbook,
	songbookExists
} from '#lib/server/songbooks.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ params }) => {
	if (!(await songbookExists(params.name))) error(404, 'Canzoniere non trovato.');
	return Response.json({ name: params.name, entries: await readSongbook(params.name) });
};

export const PUT: RequestHandler = async ({ params, request }) => {
	const { entries } = await request.json();
	if (!Array.isArray(entries) || entries.some((e) => typeof e !== 'string')) {
		error(400, "L'elenco delle canzoni non è valido.");
	}
	await writeSongbook(params.name, entries);
	return Response.json({ ok: true });
};

export const DELETE: RequestHandler = async ({ params }) => {
	if (!(await songbookExists(params.name))) error(404, 'Canzoniere non trovato.');
	await deleteSongbook(params.name);
	return Response.json({ ok: true });
};
