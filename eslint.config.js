import storybook from 'eslint-plugin-storybook'
import eslintReact from '@eslint-react/eslint-plugin'
import js from '@eslint/js'
import markdown from '@eslint/markdown'
import graphql from '@graphql-eslint/eslint-plugin'
import stylistic from '@stylistic/eslint-plugin'
import globals from 'globals'
import reactHooks from 'eslint-plugin-react-hooks'
import reactRefresh from 'eslint-plugin-react-refresh'
import simpleImportSort from 'eslint-plugin-simple-import-sort'
import tseslint from 'typescript-eslint'
import { defineConfig, globalIgnores } from 'eslint/config'

export default defineConfig([
	globalIgnores([
		'**/dist',
		'**/storybook-static',
		'**/.pnpm-store',
		'**/.tanstack',
		'apps/web/src/api/generated.ts',
		'**/routeTree.gen.ts',
	]),
	{
		files: ['**/*.{ts,tsx}'],
		extends: [
			js.configs.recommended,
			tseslint.configs.recommended,
			reactHooks.configs.flat.recommended,
			reactRefresh.configs.vite,
		],
		plugins: {
			'simple-import-sort': simpleImportSort,
			'@eslint-react': eslintReact,
			'@stylistic': stylistic,
		},
		rules: {
			semi: ['error', 'never'],
			curly: ['error', 'all'],
			eqeqeq: ['error', 'always'],
			'no-console': ['error', { allow: ['warn', 'error'] }],
			'no-nested-ternary': 'error',
			'no-unneeded-ternary': ['error', { defaultAssignment: false }],
			'no-else-return': ['error', { allowElseIf: false }],
			'no-duplicate-imports': 'error',
			'object-shorthand': ['error', 'always'],
			'prefer-arrow-callback': 'error',
			'prefer-template': 'error',
			'no-throw-literal': 'error',
			'no-unreachable': 'error',
			'@typescript-eslint/consistent-type-definitions': ['error', 'type'],
			'@typescript-eslint/no-empty-function': 'error',
			'@typescript-eslint/no-inferrable-types': 'error',
			'@eslint-react/jsx-no-useless-fragment': 'error',
			'@eslint-react/no-array-index-key': 'error',
			'@eslint-react/no-unstable-context-value': 'error',
			'@stylistic/jsx-self-closing-comp': 'error',
			'@stylistic/jsx-shorthand-boolean': 'error',
			'@stylistic/jsx-curly-brace-presence': ['error', { props: 'never', children: 'never' }],
			'simple-import-sort/imports': [
				'error',
				{
					groups: [['^\\u0000(?!.*\\.s?css$)'], ['^react', '^@?\\w'], ['^@/', '^#'], ['^\\.'], ['^\\u0000.+\\.s?css$']],
				},
			],
			'simple-import-sort/exports': 'error',
			'no-restricted-imports': [
				'error',
				{
					patterns: [{ group: ['../*'], message: 'Use the @/ alias instead.' }],
				},
			],
		},
		languageOptions: {
			globals: globals.browser,
		},
	},
	{
		files: ['apps/web/.storybook/**'],
		rules: { 'no-restricted-imports': 'off' },
	},
	{
		files: ['apps/web/src/routes/**/*.tsx'],
		rules: { 'react-refresh/only-export-components': 'off' },
	},
	{
		files: ['**/*.{graphql,graphqls}'],
		languageOptions: {
			parser: graphql.parser,
			parserOptions: {
				graphQLConfig: {
					projects: {
						schema: { schema: 'apps/api/internal/transport/graphql/schema/*.graphqls' },
						operations: {
							schema: 'apps/api/internal/transport/graphql/schema/*.graphqls',
							documents: ['apps/**/*.graphql', 'packages/**/*.graphql'],
						},
					},
				},
			},
		},
		plugins: { '@graphql-eslint': graphql },
	},
	{
		files: ['**/*.graphqls'],
		rules: {
			...graphql.configs['flat/schema-recommended'].rules,
			'@graphql-eslint/require-description': 'off',
			'@graphql-eslint/strict-id-in-types': [
				'error',
				{
					acceptedIdTypes: ['UUID'],
					exceptions: { suffixes: ['Payload'], types: ['EmailVerification'] },
				},
			],
		},
	},
	{
		files: ['**/*.graphql'],
		rules: graphql.configs['flat/operations-recommended'].rules,
	},
	{
		files: ['**/*.md'],
		plugins: { markdown },
		language: 'markdown/gfm',
		languageOptions: { frontmatter: 'yaml' },
		extends: ['markdown/recommended'],
	},
	...storybook.configs['flat/recommended'],
])
