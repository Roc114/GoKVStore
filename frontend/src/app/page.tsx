import SetOperation from '../components/SetOperation';
import GetOperation from '../components/GetOperation';
import ServiceStats from '../components/ServiceStats';
import KeyList from '../components/KeyList';

export default function Home() {
  return (
    <div className="min-h-screen bg-gray-100 py-8">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="text-center mb-8">
          <h1 className="text-4xl font-bold text-gray-900 mb-4">
            GoKVStore
          </h1>
          <p className="text-xl text-gray-600">
            A modern key-value store with RPC support
          </p>
        </div>

        {/* Main Content */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
          {/* Top Row */}
          <div className="space-y-8">
            {/* Set Operation */}
            <SetOperation />
            
            {/* Get Operation */}
            <GetOperation />
          </div>

          {/* Bottom Row */}
          <div className="space-y-8">
            {/* Service Stats */}
            <ServiceStats />
            
            {/* Key List */}
            <KeyList />
          </div>
        </div>

        {/* Footer */}
        <div className="mt-12 text-center text-gray-500">
          <p>Built with Go, Next.js, and ConnectRPC</p>
        </div>
      </div>
    </div>
  );
}
