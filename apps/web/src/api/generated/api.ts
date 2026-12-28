import { type ApiError, execute } from '../execute'
import type * as Types from './types'
import type { DocumentTypeDecoration } from '@graphql-typed-document-node/core'
import {
	useQuery,
	useSuspenseQuery,
	useMutation,
	type UseQueryOptions,
	type UseSuspenseQueryOptions,
	type UseMutationOptions,
} from '@tanstack/react-query'

export class TypedDocumentString<TResult, TVariables>
	extends String
	implements DocumentTypeDecoration<TResult, TVariables>
{
	__apiType?: NonNullable<DocumentTypeDecoration<TResult, TVariables>['__apiType']>
	private value: string
	public __meta__?: Record<string, any> | undefined

	constructor(value: string, __meta__?: Record<string, any> | undefined) {
		super(value)
		this.value = value
		this.__meta__ = __meta__
	}

	override toString(): string & DocumentTypeDecoration<TResult, TVariables> {
		return this.value
	}
}

export const MeDocument = new TypedDocumentString(`
    query Me {
  me {
    id
    email
    emailVerifiedAt
  }
}
    `)

export const useMeQuery = <TData = Types.MeQuery, TError = ApiError>(
	variables?: Types.MeQueryVariables,
	options?: Omit<UseQueryOptions<Types.MeQuery, TError, TData>, 'queryKey'> & {
		queryKey?: UseQueryOptions<Types.MeQuery, TError, TData>['queryKey']
	},
) => {
	return useQuery<Types.MeQuery, TError, TData>({
		queryKey: variables === undefined ? ['Me'] : ['Me', variables],
		queryFn: execute<Types.MeQuery, Types.MeQueryVariables>(MeDocument, variables),
		...options,
	})
}

useMeQuery.getKey = (variables?: Types.MeQueryVariables) => (variables === undefined ? ['Me'] : ['Me', variables])

export const useSuspenseMeQuery = <TData = Types.MeQuery, TError = ApiError>(
	variables?: Types.MeQueryVariables,
	options?: Omit<UseSuspenseQueryOptions<Types.MeQuery, TError, TData>, 'queryKey'> & {
		queryKey?: UseSuspenseQueryOptions<Types.MeQuery, TError, TData>['queryKey']
	},
) => {
	return useSuspenseQuery<Types.MeQuery, TError, TData>({
		queryKey: variables === undefined ? ['Me'] : ['Me', variables],
		queryFn: execute<Types.MeQuery, Types.MeQueryVariables>(MeDocument, variables),
		...options,
	})
}

useSuspenseMeQuery.getKey = (variables?: Types.MeQueryVariables) =>
	variables === undefined ? ['Me'] : ['Me', variables]

useMeQuery.fetcher = (variables?: Types.MeQueryVariables, options?: RequestInit['headers']) =>
	execute<Types.MeQuery, Types.MeQueryVariables>(MeDocument, variables, options)

export const EmailVerificationDocument = new TypedDocumentString(`
    query EmailVerification {
  emailVerification {
    email
    nextResendAt
  }
}
    `)

export const useEmailVerificationQuery = <TData = Types.EmailVerificationQuery, TError = ApiError>(
	variables?: Types.EmailVerificationQueryVariables,
	options?: Omit<UseQueryOptions<Types.EmailVerificationQuery, TError, TData>, 'queryKey'> & {
		queryKey?: UseQueryOptions<Types.EmailVerificationQuery, TError, TData>['queryKey']
	},
) => {
	return useQuery<Types.EmailVerificationQuery, TError, TData>({
		queryKey: variables === undefined ? ['EmailVerification'] : ['EmailVerification', variables],
		queryFn: execute<Types.EmailVerificationQuery, Types.EmailVerificationQueryVariables>(
			EmailVerificationDocument,
			variables,
		),
		...options,
	})
}

useEmailVerificationQuery.getKey = (variables?: Types.EmailVerificationQueryVariables) =>
	variables === undefined ? ['EmailVerification'] : ['EmailVerification', variables]

export const useSuspenseEmailVerificationQuery = <TData = Types.EmailVerificationQuery, TError = ApiError>(
	variables?: Types.EmailVerificationQueryVariables,
	options?: Omit<UseSuspenseQueryOptions<Types.EmailVerificationQuery, TError, TData>, 'queryKey'> & {
		queryKey?: UseSuspenseQueryOptions<Types.EmailVerificationQuery, TError, TData>['queryKey']
	},
) => {
	return useSuspenseQuery<Types.EmailVerificationQuery, TError, TData>({
		queryKey: variables === undefined ? ['EmailVerification'] : ['EmailVerification', variables],
		queryFn: execute<Types.EmailVerificationQuery, Types.EmailVerificationQueryVariables>(
			EmailVerificationDocument,
			variables,
		),
		...options,
	})
}

useSuspenseEmailVerificationQuery.getKey = (variables?: Types.EmailVerificationQueryVariables) =>
	variables === undefined ? ['EmailVerification'] : ['EmailVerification', variables]

useEmailVerificationQuery.fetcher = (
	variables?: Types.EmailVerificationQueryVariables,
	options?: RequestInit['headers'],
) =>
	execute<Types.EmailVerificationQuery, Types.EmailVerificationQueryVariables>(
		EmailVerificationDocument,
		variables,
		options,
	)

export const RegisterDocument = new TypedDocumentString(`
    mutation Register($input: RegisterInput!) {
  register(input: $input) {
    accessToken
  }
}
    `)

export const useRegisterMutation = <TError = ApiError, TContext = unknown>(
	options?: UseMutationOptions<Types.RegisterMutation, TError, Types.RegisterMutationVariables, TContext>,
) => {
	return useMutation<Types.RegisterMutation, TError, Types.RegisterMutationVariables, TContext>({
		mutationKey: ['Register'],
		mutationFn: (variables?: Types.RegisterMutationVariables) =>
			execute<Types.RegisterMutation, Types.RegisterMutationVariables>(RegisterDocument, variables)(),
		...options,
	})
}

useRegisterMutation.fetcher = (variables: Types.RegisterMutationVariables, options?: RequestInit['headers']) =>
	execute<Types.RegisterMutation, Types.RegisterMutationVariables>(RegisterDocument, variables, options)

export const LoginDocument = new TypedDocumentString(`
    mutation Login($input: LoginInput!) {
  login(input: $input) {
    accessToken
  }
}
    `)

export const useLoginMutation = <TError = ApiError, TContext = unknown>(
	options?: UseMutationOptions<Types.LoginMutation, TError, Types.LoginMutationVariables, TContext>,
) => {
	return useMutation<Types.LoginMutation, TError, Types.LoginMutationVariables, TContext>({
		mutationKey: ['Login'],
		mutationFn: (variables?: Types.LoginMutationVariables) =>
			execute<Types.LoginMutation, Types.LoginMutationVariables>(LoginDocument, variables)(),
		...options,
	})
}

useLoginMutation.fetcher = (variables: Types.LoginMutationVariables, options?: RequestInit['headers']) =>
	execute<Types.LoginMutation, Types.LoginMutationVariables>(LoginDocument, variables, options)

export const CreateOAuthUrlDocument = new TypedDocumentString(`
    mutation CreateOAuthUrl($input: CreateOAuthUrlInput!) {
  createOAuthUrl(input: $input) {
    url
  }
}
    `)

export const useCreateOAuthUrlMutation = <TError = ApiError, TContext = unknown>(
	options?: UseMutationOptions<Types.CreateOAuthUrlMutation, TError, Types.CreateOAuthUrlMutationVariables, TContext>,
) => {
	return useMutation<Types.CreateOAuthUrlMutation, TError, Types.CreateOAuthUrlMutationVariables, TContext>({
		mutationKey: ['CreateOAuthUrl'],
		mutationFn: (variables?: Types.CreateOAuthUrlMutationVariables) =>
			execute<Types.CreateOAuthUrlMutation, Types.CreateOAuthUrlMutationVariables>(CreateOAuthUrlDocument, variables)(),
		...options,
	})
}

useCreateOAuthUrlMutation.fetcher = (
	variables: Types.CreateOAuthUrlMutationVariables,
	options?: RequestInit['headers'],
) =>
	execute<Types.CreateOAuthUrlMutation, Types.CreateOAuthUrlMutationVariables>(
		CreateOAuthUrlDocument,
		variables,
		options,
	)

export const LoginWithOAuthDocument = new TypedDocumentString(`
    mutation LoginWithOAuth($input: LoginWithOAuthInput!) {
  loginWithOAuth(input: $input) {
    accessToken
  }
}
    `)

export const useLoginWithOAuthMutation = <TError = ApiError, TContext = unknown>(
	options?: UseMutationOptions<Types.LoginWithOAuthMutation, TError, Types.LoginWithOAuthMutationVariables, TContext>,
) => {
	return useMutation<Types.LoginWithOAuthMutation, TError, Types.LoginWithOAuthMutationVariables, TContext>({
		mutationKey: ['LoginWithOAuth'],
		mutationFn: (variables?: Types.LoginWithOAuthMutationVariables) =>
			execute<Types.LoginWithOAuthMutation, Types.LoginWithOAuthMutationVariables>(LoginWithOAuthDocument, variables)(),
		...options,
	})
}

useLoginWithOAuthMutation.fetcher = (
	variables: Types.LoginWithOAuthMutationVariables,
	options?: RequestInit['headers'],
) =>
	execute<Types.LoginWithOAuthMutation, Types.LoginWithOAuthMutationVariables>(
		LoginWithOAuthDocument,
		variables,
		options,
	)

export const RefreshDocument = new TypedDocumentString(`
    mutation Refresh {
  refresh {
    accessToken
  }
}
    `)

export const useRefreshMutation = <TError = ApiError, TContext = unknown>(
	options?: UseMutationOptions<Types.RefreshMutation, TError, Types.RefreshMutationVariables, TContext>,
) => {
	return useMutation<Types.RefreshMutation, TError, Types.RefreshMutationVariables, TContext>({
		mutationKey: ['Refresh'],
		mutationFn: (variables?: Types.RefreshMutationVariables) =>
			execute<Types.RefreshMutation, Types.RefreshMutationVariables>(RefreshDocument, variables)(),
		...options,
	})
}

useRefreshMutation.fetcher = (variables?: Types.RefreshMutationVariables, options?: RequestInit['headers']) =>
	execute<Types.RefreshMutation, Types.RefreshMutationVariables>(RefreshDocument, variables, options)

export const VerifyEmailDocument = new TypedDocumentString(`
    mutation VerifyEmail($input: VerifyEmailInput!) {
  verifyEmail(input: $input)
}
    `)

export const useVerifyEmailMutation = <TError = ApiError, TContext = unknown>(
	options?: UseMutationOptions<Types.VerifyEmailMutation, TError, Types.VerifyEmailMutationVariables, TContext>,
) => {
	return useMutation<Types.VerifyEmailMutation, TError, Types.VerifyEmailMutationVariables, TContext>({
		mutationKey: ['VerifyEmail'],
		mutationFn: (variables?: Types.VerifyEmailMutationVariables) =>
			execute<Types.VerifyEmailMutation, Types.VerifyEmailMutationVariables>(VerifyEmailDocument, variables)(),
		...options,
	})
}

useVerifyEmailMutation.fetcher = (variables: Types.VerifyEmailMutationVariables, options?: RequestInit['headers']) =>
	execute<Types.VerifyEmailMutation, Types.VerifyEmailMutationVariables>(VerifyEmailDocument, variables, options)

export const ResendEmailVerificationDocument = new TypedDocumentString(`
    mutation ResendEmailVerification {
  resendEmailVerification {
    email
    nextResendAt
  }
}
    `)

export const useResendEmailVerificationMutation = <TError = ApiError, TContext = unknown>(
	options?: UseMutationOptions<
		Types.ResendEmailVerificationMutation,
		TError,
		Types.ResendEmailVerificationMutationVariables,
		TContext
	>,
) => {
	return useMutation<
		Types.ResendEmailVerificationMutation,
		TError,
		Types.ResendEmailVerificationMutationVariables,
		TContext
	>({
		mutationKey: ['ResendEmailVerification'],
		mutationFn: (variables?: Types.ResendEmailVerificationMutationVariables) =>
			execute<Types.ResendEmailVerificationMutation, Types.ResendEmailVerificationMutationVariables>(
				ResendEmailVerificationDocument,
				variables,
			)(),
		...options,
	})
}

useResendEmailVerificationMutation.fetcher = (
	variables?: Types.ResendEmailVerificationMutationVariables,
	options?: RequestInit['headers'],
) =>
	execute<Types.ResendEmailVerificationMutation, Types.ResendEmailVerificationMutationVariables>(
		ResendEmailVerificationDocument,
		variables,
		options,
	)
