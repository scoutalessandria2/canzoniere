import { error } from '@sveltejs/kit';
import { toSetlist } from '@canzoniere/shared/setlists';
import {
	readSetlist,
	writeSetlist,
	deleteSetlist,
	setlistExists
} from '#lib/server/setlists.js';
import type { RequestHandler } from './$types';

export const GET: RequestHandler = async ({ params }) => {
	if (!(await setlistExists(params.name))) error(404, 'Scaletta non trovata.');
	return Response.json({ name: params.name, ...(await readSetlist(params.name)) });
};

export const PUT: RequestHandler = async ({ params, request }) => {
	if (!(await setlistExists(params.name))) error(404, 'Scaletta non trovata.');
	let setlist;
	try {
		setlist = toSetlist(await request.json(), `${params.name}.json`);
	} catch (e) {
		error(400, e instanceof Error ? e.message : String(e));
	}
	await writeSetlist(params.name, setlist);
	return Response.json({ ok: true });
};

export const DELETE: RequestHandler = async ({ params }) => {
	if (!(await setlistExists(params.name))) error(404, 'Scaletta non trovata.');
	await deleteSetlist(params.name);
	return Response.json({ ok: true });
};
