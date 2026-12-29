export default function LoginPage() {
    return (
        <main>
            <h1>Fikaにログイン</h1>

            <form method="POST" action="/api/login">
                <div>
                    <label htmlFor="email">メールアドレス</label>
                    <input
                        id="email"
                        name="email"
                        type="email"
                        autoComplete="email"
                        required
                    />
                </div>
                
                <div>
                    <label htmlFor="password">パスワード</label>
                    <input
                        id="password"
                        name="password"
                        type="password"
                        autoComplete="current-password"
                        required
                    />
                </div>

                <button type="submit">送信</button>
            </form>
        </main>
    );
}