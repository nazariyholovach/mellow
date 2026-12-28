/** Internal type. DO NOT USE DIRECTLY. */
type Exact<T extends { [key: string]: unknown }> = { [K in keyof T]: T[K] }
/** Internal type. DO NOT USE DIRECTLY. */
export type Incremental<T> = T | { [P in keyof T]?: P extends ' $fragmentName' | '__typename' ? T[P] : never }
export type CreateOAuthUrlInput = {
	provider: OAuthProvider
}

export type LoginInput = {
	email: string
	password: string
}

export type LoginWithOAuthInput = {
	code: string
	provider: OAuthProvider
	state: string
}

export type OAuthProvider = 'GOOGLE'

export type RegisterInput = {
	email: string
	password: string
}

export type VerifyEmailInput = {
	code: string
}

export type MeQueryVariables = Exact<{ [key: string]: never }>

export type MeQuery = {
	me: {
		id: string
		email: string
		emailVerifiedAt: string | null
	}
}

export type EmailVerificationQueryVariables = Exact<{ [key: string]: never }>

export type EmailVerificationQuery = {
	emailVerification: {
		email: string
		nextResendAt: string
	}
}

export type RegisterMutationVariables = Exact<{
	input: RegisterInput
}>

export type RegisterMutation = {
	register: {
		accessToken: string
	}
}

export type LoginMutationVariables = Exact<{
	input: LoginInput
}>

export type LoginMutation = {
	login: {
		accessToken: string
	}
}

export type CreateOAuthUrlMutationVariables = Exact<{
	input: CreateOAuthUrlInput
}>

export type CreateOAuthUrlMutation = {
	createOAuthUrl: {
		url: string
	}
}

export type LoginWithOAuthMutationVariables = Exact<{
	input: LoginWithOAuthInput
}>

export type LoginWithOAuthMutation = {
	loginWithOAuth: {
		accessToken: string
	}
}

export type RefreshMutationVariables = Exact<{ [key: string]: never }>

export type RefreshMutation = {
	refresh: {
		accessToken: string
	}
}

export type VerifyEmailMutationVariables = Exact<{
	input: VerifyEmailInput
}>

export type VerifyEmailMutation = {
	verifyEmail: boolean
}

export type ResendEmailVerificationMutationVariables = Exact<{ [key: string]: never }>

export type ResendEmailVerificationMutation = {
	resendEmailVerification: {
		email: string
		nextResendAt: string
	}
}
