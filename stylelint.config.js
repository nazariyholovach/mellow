const spacingProperties =
	'/^(margin|padding|gap|row-gap|column-gap|inset|top|right|bottom|left|width|height|min-width|min-height|max-width|max-height)(-.+)?$/'
const rawLength = '/^-?\\d*\\.?\\d+(px|rem|em)\\b/'

export default {
	extends: ['stylelint-config-standard', 'stylelint-config-clean-order'],
	referenceFiles: ['apps/web/src/ui/styles/tokens/*.css'],
	ignoreFiles: ['**/dist/**', '**/storybook-static/**', '**/node_modules/**'],
	rules: {
		'import-notation': 'string',
		'at-rule-empty-line-before': null,
		'custom-property-empty-line-before': null,
		'no-unknown-custom-properties': true,
		'color-no-hex': true,
		'function-disallowed-list': ['rgb', 'rgba', 'hsl', 'hsla', 'hwb', 'oklch', 'cubic-bezier'],
		'declaration-property-value-disallowed-list': {
			[spacingProperties]: [rawLength],
		},
		'declaration-property-value-allowed-list': {
			'font-family': ['/^var\\(--font-/', 'inherit'],
			'font-size': ['/^var\\(--(text|control-text)/', 'inherit'],
			'font-weight': ['/^var\\(--weight-/', 'inherit'],
			'line-height': ['/^var\\(--leading-/', 'inherit'],
			'letter-spacing': ['/^var\\(--tracking-/', 'inherit'],
		},
	},
	overrides: [
		{
			files: ['**/styles/tokens/**/*.css'],
			rules: {
				'color-no-hex': null,
				'function-disallowed-list': null,
				'declaration-property-value-disallowed-list': null,
				'declaration-property-value-allowed-list': null,
			},
		},
	],
}
