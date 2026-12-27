import { tanstackRouter } from '@tanstack/router-plugin/vite'
import react from '@vitejs/plugin-react'
import path from 'node:path'
import { loadEnv } from 'vite'
import { defineConfig } from 'vitest/config'

import { imageImport } from './vite/imageImport.ts'

const rootDir = path.resolve(import.meta.dirname, '../..')

export default defineConfig(({ mode }) => {
	const env = loadEnv(mode, rootDir, '')

	return {
		plugins: [
			tanstackRouter({ autoCodeSplitting: true, generatedRouteTree: './src/lib/routeTree.gen.ts' }),
			react(),
			imageImport(),
		],
		resolve: { tsconfigPaths: true },
		envDir: rootDir,
		server: {
			port: Number(env.WEB_PORT) || 3000,
			proxy: { '/graphql': `http://api:${env.API_PORT || 8080}` },
			strictPort: true,
		},
		test: {
			environment: 'happy-dom',
			include: ['src/**/*.spec.{ts,tsx}'],
			setupFiles: ['./vitest.setup.ts'],
			pool: 'vmThreads',
			clearMocks: true,
		},
	}
})
