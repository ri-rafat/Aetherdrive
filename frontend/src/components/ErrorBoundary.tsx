// React ErrorBoundary — guarantees the app can NEVER silently die into a
// blank/black screen. If any child throws during render, lifecycle, or in an
// event handler, we catch it and render a styled fallback card showing the
// exact error message plus a "Reload Workspace" button.
//
// Usage: <ErrorBoundary fallback={<ErrorFallback />}><App /></ErrorBoundary>
import React, { type ReactNode } from "react";

interface ErrorBoundaryProps {
  children: ReactNode;
  fallback?: ReactNode;
}

export interface ErrorInfo {
  message: string;
  componentStack: string;
}

function DefaultFallback({ error, reset }: { error: ErrorInfo; reset: () => void }) {
  return (
    <div className="h-full grid place-items-center bg-canvas p-6 dot-grid text-center">
      <div className="card rounded-panel max-w-md px-8 py-10 shadow-pop">
        <div className="w-10 h-10 mx-auto rounded-full bg-danger/10 grid place-items-center mb-4">
          <span className="text-danger font-bold text-[24px]">!</span>
        </div>
        <h2 className="text-[16px] font-semibold tracking-tight mb-2">Workspace encountered an error</h2>
        <p className="text-[13px] text-secondary mb-6 break-words whitespace-pre-wrap">
          {error.message}
        </p>
        <button
          onClick={reset}
          className="w-full h-11 rounded-xl bg-accent text-[#042F2E] font-semibold hover:opacity-90"
        >
          Reload Workspace
        </button>
      </div>
    </div>
  );
}

export class ErrorBoundary extends React.Component<
  ErrorBoundaryProps,
  { hasError: boolean; error: ErrorInfo | null }
> {
  constructor(props: ErrorBoundaryProps) {
    super(props);
    this.state = { hasError: false, error: null };
  }

  static getDerivedStateFromError(error: Error): { hasError: boolean; error: ErrorInfo } {
    return {
      hasError: true,
      error: {
        message: error?.message ?? "An unknown render error occurred",
        componentStack: error?.stack ?? "",
      },
    };
  }

  componentDidCatch(error: Error, errorInfo: React.ErrorInfo) {
    // Surface the exact crash for diagnosis without ever showing a blank screen.
    // eslint-disable-next-line no-console
    console.error("[AetherDrive ErrorBoundary] caught render error:", error, errorInfo.componentStack);
  }

  reset = () => {
    this.setState({ hasError: false, error: null });
    window.location.reload();
  };

  render() {
    if (this.state.hasError) {
      const fallback = this.props.fallback ?? <DefaultFallback
        error={this.state.error!}
        reset={this.reset}
      />;
      return <>{fallback}</>;
    }
    return this.props.children;
  }
}

export default ErrorBoundary;
