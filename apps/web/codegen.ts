import type { CodegenConfig } from '@graphql-codegen/cli'

const typeConfig = {
	useTypeImports: true,
	strictScalars: true,
	scalars: {
		UUID: 'string',
		Email: 'string',
		Timestamp: 'string',
		URL: 'string',
	},
}

const config: CodegenConfig = {
	schema: '../api/internal/transport/graphql/schema/*.graphqls',
	documents: 'src/**/*.graphql',
	hooks: { afterAllFileWrite: 'prettier --write' },
	generates: {
		'src/api/generated/types.ts': {
			plugins: ['typescript-operations'],
			config: {
				...typeConfig,
				printFieldsOnNewLines: true,
			},
		},
		'src/api/generated/api.ts': {
			plugins: [
				{ add: { content: "import { type ApiError, execute } from '../execute'" } },
				{ add: { content: "import type * as Types from './types'" } },
				'typescript-react-query',
			],
			config: {
				...typeConfig,
				importOperationTypesFrom: 'Types',
				reactQueryVersion: 5,
				fetcher: 'execute',
				errorType: 'ApiError',
				exposeQueryKeys: true,
				exposeFetcher: true,
				addSuspenseQuery: true,
			},
		},
	},
}

export default config
