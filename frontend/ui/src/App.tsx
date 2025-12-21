import { useEffect, useState } from "react" //react hooks

//frontend contract with backend (when it receives metrics from backend this is hwat it should look like)
type Metrics = {
  total: number
  success: number
  fail: number
  rps: number
  avg: number
  min: number
  max: number
  p50: number
  p90: number
  p95: number
  p99: number
}

function App() {
  //fetches load testing metrics from the go backend and renders them to the browser
  const [metrics, setMetrics] = useState<Metrics | null>(null)
  const [error, setError] = useState<string | null>(null)

  //auto refreshes page with metrics
  useEffect(() => {
    const fetchMetrics = () => {
      fetch("/api/metrics")
        .then((res) => {
          if (!res.ok) {
            throw new Error(`HTTP ${res.status}`)
          }
          return res.json()
        })
        .then((data: Metrics) => {
          setMetrics(data)
          setError(null)
        })
        .catch((err) => {
          setError(err.message)
        })
    }

    // fetch immediately
    fetchMetrics()

    // then fetch every 1 second
    const intervalId = setInterval(fetchMetrics, 1000)

    // cleanup when component unmounts
    return () => clearInterval(intervalId)
  }, [])

  if (error) {
    return <div>Error: {error}</div>
  }

  if (!metrics) {
    return <div>Loading metrics...</div>
  }

  return (
    <div style={{ padding: "1rem", fontFamily: "monospace" }}>
      <h1>Load Tester Metrics</h1>
      <div>Total: {metrics.total}</div>
      <div>Success: {metrics.success}</div>
      <div>Fail: {metrics.fail}</div>
      <div>RPS: {metrics.rps}</div>
      <div>Min: {metrics.min}ms</div>
      <div>Max: {metrics.max}ms</div>
      <div>Avg: {metrics.avg}ms</div>
      <div>P50: {metrics.p50}ms</div>
      <div>P90: {metrics.p90}ms</div>
      <div>P95: {metrics.p95}ms</div>
      <div>P99: {metrics.p99}ms</div>
    </div>
  )
}

export default App
