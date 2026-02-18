interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label: string
  error?: string
  prefix?: string
}

export default function Input({ label, error, prefix, className = '', ...props }: InputProps) {
  return (
    <div className="mb-4">
      <label className="block text-sm font-semibold text-gray-700 mb-2">
        {label}
      </label>
      <div className="relative">
        {prefix && (
          <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
            <span className="text-gray-500 sm:text-sm font-medium">{prefix}</span>
          </div>
        )}
        <input
          {...props}
          className={`w-full ${prefix ? 'pl-10' : 'px-4'} py-3 border-2 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all duration-200 shadow-sm hover:border-blue-300 ${
            error ? 'border-red-500' : 'border-gray-200'
          } ${className}`}
        />
      </div>
      {error && <p className="mt-2 text-sm text-red-600 font-medium animate-shake">{error}</p>}
    </div>
  )
}
