interface Props {
    type: 'dashboard' | 'card' | 'chart';
  }
  
  export function SkeletonLoader({ type }: Props) {
    if (type === 'dashboard') {
      return (
        <div className="space-y-4">
          <div className="h-8 bg-gray-700 rounded w-1/2 animate-pulse"></div>
          <div className="grid grid-cols-4 gap-4">
            {[...Array(4)].map((_, i) => (
              <div key={i} className="h-24 bg-gray-700 rounded animate-pulse"></div>
            ))}
          </div>
          <div className="h-64 bg-gray-700 rounded animate-pulse"></div>
        </div>
      );
    }
    return null;
  }