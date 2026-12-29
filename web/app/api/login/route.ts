export async function POST(request: Request) {
    const formData = await request.formData();
    const email = formData.get("email");
    const password = String(formData.get("password") ?? "");
    
    console.log("POST GET:", { email, passwordLength: password.length});

    return new Response(`GET: ${email}`, {
        status: 200,
        headers: { "Content-Type": "text/plain; charset=utf-8"}
    });
}