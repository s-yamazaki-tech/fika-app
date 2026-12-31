import { pool } from "../../../lib/db"

export async function GET() {
    try {
        const result = await pool.query(
            "SELECT current_database() AS db, NOW() AS now"
        );
        return Response.json(result.rows[0]);
    } catch(err) {
        console.error("Database health check failed:", err);
        return Response.json({ ok: false }, { status: 500 });
    }
}