import react from '@vitejs/plugin-react'
import path from 'node:path'
import { loadEnv } from 'vite'
import { defineConfig } from 'vitest/config'
const rootDir = path.resolve(import.meta.dirname, '../..')

export default defineConfig(({ mode }) => {
	const env = loadEnv(mode, rootDir, '')

	return {
		plugins: [react()],
		resolve: { tsconfigPaths: true },
		envDir: rootDir,
		server: {
			port: Number(env.WEB_PORT) || 3000,
			strictPort: true,
		},
		test: {
			environment: 'happy-dom',
			include: ['src/**/*.spec.{ts,tsx}'],
			setupFiles: ['./vitest.setup.ts'],
			clearMocks: true,
		},
	}
})
