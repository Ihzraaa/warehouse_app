interface CardProps {
  title: string
  value: string | number
  icon?: React.ReactNode
  color?: string
}

const colorClasses: Record<string, { border: string; bg: string; text: string }> = {
  blue: { border: 'border-blue-500', bg: 'bg-blue-50', text: 'text-blue-600' },
  green: { border: 'border-green-500', bg: 'bg-green-50', text: 'text-green-600' },
  yellow: { border: 'border-yellow-500', bg: 'bg-yellow-50', text: 'text-yellow-600' },
  red: { border: 'border-red-500', bg: 'bg-red-50', text: 'text-red-600' },
  purple: { border: 'border-purple-500', bg: 'bg-purple-50', text: 'text-purple-600' },
}

export default function Card({ title, value, icon, color = 'blue' }: CardProps) {
  const colors = colorClasses[color] || colorClasses.blue
  
  return (
    <div className={`bg-white rounded-xl shadow-lg p-6 border-l-4 ${colors.border} hover:shadow-xl transform hover:-translate-y-1 transition-all duration-300 animate-slideUp`}>
      <div className="flex items-center justify-between">
        <div>
          <p className="text-sm text-gray-500 mb-2 font-medium uppercase tracking-wide">{title}</p>
          <p className="text-3xl font-bold text-gray-800 mb-1">{value}</p>
        </div>
        {icon && (
          <div className={`${colors.bg} ${colors.text} p-4 rounded-full text-2xl`}>
            {icon}
          </div>
        )}
      </div>
    </div>
  )
}
