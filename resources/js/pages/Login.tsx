import { Form, Link } from '@inertiajs/react';

export default function Login() {
    return (
        <div className="grid min-h-dvh place-items-center bg-ink p-6">
            <main className="w-full max-w-sm rounded-lg bg-white p-8">
                <Link href="/" className="text-5xl leading-none font-extrabold tracking-tighter text-ink">
                    Kruste
                </Link>
                <h1 className="mt-4 text-xl font-semibold">Log in to manage deliveries</h1>
                <Form action="/login" method="post" className="mt-6 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <label className="block font-semibold">
                                Email
                                <input
                                    type="email"
                                    name="email"
                                    required
                                    autoComplete="username"
                                    className="field font-normal"
                                />
                                {errors.email && <span className="mt-1 block text-sm text-poppy">{errors.email}</span>}
                            </label>
                            <label className="block font-semibold">
                                Password
                                <input
                                    type="password"
                                    name="password"
                                    required
                                    autoComplete="current-password"
                                    className="field font-normal"
                                />
                            </label>
                            <button type="submit" disabled={processing} className="button w-full">
                                Log in
                            </button>
                        </>
                    )}
                </Form>
            </main>
        </div>
    );
}
