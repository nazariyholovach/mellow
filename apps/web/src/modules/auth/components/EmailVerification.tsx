import { useState } from 'react'

import { useResendEmailVerificationMutation, useVerifyEmailMutation } from '@/api'
import { dayjs } from '@/lib/dayjs'
import { RequestError } from '@/lib/form'
import { authErrors } from '@/modules/auth/constants/errors'
import { Anchor, CodeInput, Heading, InkButton, Logo, Marker, Text } from '@/ui/components/atoms'
import { Flex, Spinner } from '@/ui/components/primitives'
import { useCountdown } from '@/ui/hooks'

import styles from './EmailVerification.module.css'
import { MailScene } from './MailScene'

const codeLength = 6

type Props = {
	email: string
	nextResendAt: string
	onSuccess: () => void
}

export function EmailVerification({ email, nextResendAt: initialNextResendAt, onSuccess }: Props) {
	const [code, setCode] = useState('')
	const [nextResendAt, setNextResendAt] = useState(initialNextResendAt)
	const secondsLeft = useCountdown(nextResendAt)

	const verification = useVerifyEmailMutation({ onSuccess })

	const resend = useResendEmailVerificationMutation({
		onSuccess: ({ resendEmailVerification }) => {
			setNextResendAt(resendEmailVerification.nextResendAt)
			setCode('')
			verification.reset()
		},
		onError: ({ code }) => {
			if (code === 'EMAIL_ALREADY_VERIFIED') {
				onSuccess()
			}
		},
	})

	const changeCode = (newCode: string) => {
		if (newCode === code) {
			return
		}

		setCode(newCode)
		verification.reset()
		resend.reset()

		if (newCode.length === codeLength) {
			verification.mutate({ input: { code: newCode } })
		}
	}

	return (
		<Flex as="main" className={styles.root} vertical align="center" justify="center" gap="lg">
			<Logo withName />
			<MailScene />
			<Flex vertical align="center" gap="xs">
				<Heading level={1} size="lg">
					You’ve got <Marker>mail</Marker>
				</Heading>
				<Text size="lg" muted>
					Type the {codeLength}-digit code we sent to{' '}
					<Text as="span" size="lg" strong>
						{email}
					</Text>
				</Text>
			</Flex>
			<Flex className={styles.code} vertical>
				<CodeInput
					autoFocus
					aria-label={`${codeLength}-digit code`}
					aria-invalid={verification.isError || undefined}
					length={codeLength}
					readOnly={verification.isPending || resend.isPending}
					value={code}
					onValueChange={changeCode}
				/>
				<Flex align="center" justify="center">
					{verification.isPending && <Spinner tone="pink" size="sm" />}
					{resend.isSuccess && (
						<Text role="status" muted>
							New code sent. The previous one no longer works.
						</Text>
					)}
					<RequestError
						code={verification.error?.code ?? resend.error?.code}
						isPending={verification.isPending || resend.isPending}
						messages={authErrors}
					/>
				</Flex>
			</Flex>
			<InkButton
				className={styles.resend}
				size="lg"
				disabled={secondsLeft > 0 || verification.isPending}
				isLoading={resend.isPending}
				onClick={() => resend.mutate({})}
			>
				{secondsLeft > 0 ? `Resend in ${dayjs.duration(secondsLeft, 'seconds').format('m:ss')}` : 'Resend code'}
			</InkButton>
			<Text muted>
				Wrong email? <Anchor to="/register">Use another one</Anchor>
			</Text>
		</Flex>
	)
}
