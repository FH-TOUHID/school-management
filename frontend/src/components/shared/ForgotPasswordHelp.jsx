export default function ForgotPasswordHelp() {
  return <details className="rounded-xl border border-zinc-200 bg-zinc-50 p-3 text-sm">
    <summary className="cursor-pointer text-right font-semibold text-[#4D7C0F]">Forgot password?</summary>
    <div className="mt-3 space-y-2 text-xs leading-5 text-zinc-600">
      <p>Teachers and students: contact your school administrator to verify your identity and receive a temporary password. Change it at your next login.</p>
      <p>Administrator: contact the authorized server operator for offline password recovery.</p>
      <p>Your existing school records will remain unchanged.</p>
    </div>
  </details>;
}
