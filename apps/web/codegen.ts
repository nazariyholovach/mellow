import type { CodegenConfig } from '@graphql-codegen/cli'

const config: CodegenConfig = {
	schema: '../api/internal/transport/graphql/schema/*.graphqls',
	documents: 'src/**/*.graphql',
	generates: {
		'src/api/generated.ts': {
			plugins: [
				{ add: { content: "import { type ApiError, execute } from './execute';" } },
				'typescript-operations',
				'typescript-react-query',
			],
			config: {
				reactQueryVersion: 5,
				fetcher: 'execute',
				errorType: 'ApiError',
				useTypeImports: true,
				exposeQueryKeys: true,
				addSuspenseQuery: true,
				strictScalars: true,
				scalars: { UUID: 'string', Email: 'string', Timestamp: 'string', URL: 'string' },
			},
		},
	},
}

export default config
