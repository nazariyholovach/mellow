import { type ApiError, execute } from './execute';
import type { DocumentTypeDecoration } from '@graphql-typed-document-node/core';
import { useQuery, useSuspenseQuery, useMutation, type UseQueryOptions, type UseSuspenseQueryOptions, type UseMutationOptions } from '@tanstack/react-query';
/** Internal type. DO NOT USE DIRECTLY. */
type Exact<T extends { [key: string]: unknown }> = { [K in keyof T]: T[K] };
/** Internal type. DO NOT USE DIRECTLY. */
export type Incremental<T> = T | { [P in keyof T]?: P extends ' $fragmentName' | '__typename' ? T[P] : never };
export type LoginInput = {
  email: string;
  password: string;
};

export type RegisterInput = {
  email: string;
  password: string;
};

export type VerifyEmailInput = {
  code: string;
};

export type EmailVerificationQueryVariables = Exact<{ [key: string]: never; }>;


export type EmailVerificationQuery = { emailVerification: { email: string, nextResendAt: string } };

export type RegisterMutationVariables = Exact<{
  input: RegisterInput;
}>;


export type RegisterMutation = { register: { accessToken: string } };

export type LoginMutationVariables = Exact<{
  input: LoginInput;
}>;


export type LoginMutation = { login: { accessToken: string } };

export type RefreshMutationVariables = Exact<{ [key: string]: never; }>;


export type RefreshMutation = { refresh: { accessToken: string } };

export type VerifyEmailMutationVariables = Exact<{
  input: VerifyEmailInput;
}>;


export type VerifyEmailMutation = { verifyEmail: boolean };

export type ResendEmailVerificationMutationVariables = Exact<{ [key: string]: never; }>;


export type ResendEmailVerificationMutation = { resendEmailVerification: { email: string, nextResendAt: string } };


export class TypedDocumentString<TResult, TVariables>
  extends String
  implements DocumentTypeDecoration<TResult, TVariables>
{
  __apiType?: NonNullable<DocumentTypeDecoration<TResult, TVariables>['__apiType']>;
  private value: string;
  public __meta__?: Record<string, any> | undefined;

  constructor(value: string, __meta__?: Record<string, any> | undefined) {
    super(value);
    this.value = value;
    this.__meta__ = __meta__;
  }

  override toString(): string & DocumentTypeDecoration<TResult, TVariables> {
    return this.value;
  }
}

export const EmailVerificationDocument = new TypedDocumentString(`
    query EmailVerification {
  emailVerification {
    email
    nextResendAt
  }
}
    `);

export const useEmailVerificationQuery = <
      TData = EmailVerificationQuery,
      TError = ApiError
    >(
      variables?: EmailVerificationQueryVariables,
      options?: Omit<UseQueryOptions<EmailVerificationQuery, TError, TData>, 'queryKey'> & { queryKey?: UseQueryOptions<EmailVerificationQuery, TError, TData>['queryKey'] }
    ) => {
    
    return useQuery<EmailVerificationQuery, TError, TData>(
      {
    queryKey: variables === undefined ? ['EmailVerification'] : ['EmailVerification', variables],
    queryFn: execute<EmailVerificationQuery, EmailVerificationQueryVariables>(EmailVerificationDocument, variables),
    ...options
  }
    )};

useEmailVerificationQuery.getKey = (variables?: EmailVerificationQueryVariables) => variables === undefined ? ['EmailVerification'] : ['EmailVerification', variables];

export const useSuspenseEmailVerificationQuery = <
      TData = EmailVerificationQuery,
      TError = ApiError
    >(
      variables?: EmailVerificationQueryVariables,
      options?: Omit<UseSuspenseQueryOptions<EmailVerificationQuery, TError, TData>, 'queryKey'> & { queryKey?: UseSuspenseQueryOptions<EmailVerificationQuery, TError, TData>['queryKey'] }
    ) => {
    
    return useSuspenseQuery<EmailVerificationQuery, TError, TData>(
      {
    queryKey: variables === undefined ? ['EmailVerification'] : ['EmailVerification', variables],
    queryFn: execute<EmailVerificationQuery, EmailVerificationQueryVariables>(EmailVerificationDocument, variables),
    ...options
  }
    )};

useSuspenseEmailVerificationQuery.getKey = (variables?: EmailVerificationQueryVariables) => variables === undefined ? ['EmailVerification'] : ['EmailVerification', variables];

export const RegisterDocument = new TypedDocumentString(`
    mutation Register($input: RegisterInput!) {
  register(input: $input) {
    accessToken
  }
}
    `);

export const useRegisterMutation = <
      TError = ApiError,
      TContext = unknown
    >(options?: UseMutationOptions<RegisterMutation, TError, RegisterMutationVariables, TContext>) => {
    
    return useMutation<RegisterMutation, TError, RegisterMutationVariables, TContext>(
      {
    mutationKey: ['Register'],
    mutationFn: (variables?: RegisterMutationVariables) => execute<RegisterMutation, RegisterMutationVariables>(RegisterDocument, variables)(),
    ...options
  }
    )};

export const LoginDocument = new TypedDocumentString(`
    mutation Login($input: LoginInput!) {
  login(input: $input) {
    accessToken
  }
}
    `);

export const useLoginMutation = <
      TError = ApiError,
      TContext = unknown
    >(options?: UseMutationOptions<LoginMutation, TError, LoginMutationVariables, TContext>) => {
    
    return useMutation<LoginMutation, TError, LoginMutationVariables, TContext>(
      {
    mutationKey: ['Login'],
    mutationFn: (variables?: LoginMutationVariables) => execute<LoginMutation, LoginMutationVariables>(LoginDocument, variables)(),
    ...options
  }
    )};

export const RefreshDocument = new TypedDocumentString(`
    mutation Refresh {
  refresh {
    accessToken
  }
}
    `);

export const useRefreshMutation = <
      TError = ApiError,
      TContext = unknown
    >(options?: UseMutationOptions<RefreshMutation, TError, RefreshMutationVariables, TContext>) => {
    
    return useMutation<RefreshMutation, TError, RefreshMutationVariables, TContext>(
      {
    mutationKey: ['Refresh'],
    mutationFn: (variables?: RefreshMutationVariables) => execute<RefreshMutation, RefreshMutationVariables>(RefreshDocument, variables)(),
    ...options
  }
    )};

export const VerifyEmailDocument = new TypedDocumentString(`
    mutation VerifyEmail($input: VerifyEmailInput!) {
  verifyEmail(input: $input)
}
    `);

export const useVerifyEmailMutation = <
      TError = ApiError,
      TContext = unknown
    >(options?: UseMutationOptions<VerifyEmailMutation, TError, VerifyEmailMutationVariables, TContext>) => {
    
    return useMutation<VerifyEmailMutation, TError, VerifyEmailMutationVariables, TContext>(
      {
    mutationKey: ['VerifyEmail'],
    mutationFn: (variables?: VerifyEmailMutationVariables) => execute<VerifyEmailMutation, VerifyEmailMutationVariables>(VerifyEmailDocument, variables)(),
    ...options
  }
    )};

export const ResendEmailVerificationDocument = new TypedDocumentString(`
    mutation ResendEmailVerification {
  resendEmailVerification {
    email
    nextResendAt
  }
}
    `);

export const useResendEmailVerificationMutation = <
      TError = ApiError,
      TContext = unknown
    >(options?: UseMutationOptions<ResendEmailVerificationMutation, TError, ResendEmailVerificationMutationVariables, TContext>) => {
    
    return useMutation<ResendEmailVerificationMutation, TError, ResendEmailVerificationMutationVariables, TContext>(
      {
    mutationKey: ['ResendEmailVerification'],
    mutationFn: (variables?: ResendEmailVerificationMutationVariables) => execute<ResendEmailVerificationMutation, ResendEmailVerificationMutationVariables>(ResendEmailVerificationDocument, variables)(),
    ...options
  }
    )};
