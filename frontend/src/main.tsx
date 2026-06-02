import React, { useEffect, useMemo, useState } from "react";
import { createRoot } from "react-dom/client";
import "./styles.css";

type Quote = {
  symbol: string;
  name: string;
  market: string;
  price: number;
  change: number;
  changePercent: number;
  volume: number;
};

type MarketOverview = {
  market: string;
  timestamp: string;
  items: Quote[];
};

type Analysis = {
  symbol: string;
  summary: string;
  risks: string[];
  dataQuality: string;
  disclaimer: string;
};

const API_BASE = "http://localhost:8080";

function App() {
  const [overview, setOverview] = useState<MarketOverview | null>(null);
  const [selected, setSelected] = useState("AAPL");
  const [analysis, setAnalysis] = useState<Analysis | null>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    fetch(`${API_BASE}/api/v1/markets/overview`)
      .then((res) => res.json())
      .then(setOverview)
      .catch(() => setOverview(null));
  }, []);

  const selectedQuote = useMemo(
    () => overview?.items.find((item) => item.symbol === selected),
    [overview, selected]
  );

  async function runAnalysis(symbol: string) {
    setLoading(true);
    setAnalysis(null);
    try {
      const res = await fetch(`${API_BASE}/api/v1/ai/analyze-stock`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ symbol }),
      });
      setAnalysis(await res.json());
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="shell">
      <section className="topbar">
        <div>
          <p className="eyebrow">AWS Practice Project</p>
          <h1>Finance AI Agent</h1>
        </div>
        <div className="status">
          <span className="dot" />
          Go API + Mock Market Data
        </div>
      </section>

      <section className="grid">
        <div className="panel wide">
          <div className="panelHeader">
            <h2>Market Overview</h2>
            <span>{overview?.timestamp ?? "Waiting for backend"}</span>
          </div>
          <div className="table">
            {(overview?.items ?? []).map((quote) => (
              <button
                className={quote.symbol === selected ? "row active" : "row"}
                key={quote.symbol}
                onClick={() => setSelected(quote.symbol)}
              >
                <strong>{quote.symbol}</strong>
                <span>{quote.name}</span>
                <span>${quote.price.toFixed(2)}</span>
                <span className={quote.changePercent >= 0 ? "up" : "down"}>
                  {quote.changePercent >= 0 ? "+" : ""}
                  {quote.changePercent.toFixed(2)}%
                </span>
              </button>
            ))}
          </div>
        </div>

        <div className="panel">
          <div className="panelHeader">
            <h2>Stock Detail</h2>
            <span>{selectedQuote?.market ?? "US"}</span>
          </div>
          <div className="quoteHero">
            <span>{selectedQuote?.symbol ?? selected}</span>
            <strong>${selectedQuote?.price.toFixed(2) ?? "--"}</strong>
            <em className={(selectedQuote?.changePercent ?? 0) >= 0 ? "up" : "down"}>
              {(selectedQuote?.changePercent ?? 0) >= 0 ? "+" : ""}
              {selectedQuote?.changePercent.toFixed(2) ?? "0.00"}%
            </em>
          </div>
          <button className="primary" onClick={() => runAnalysis(selected)}>
            {loading ? "Analyzing..." : "Generate AI Analysis"}
          </button>
        </div>

        <div className="panel wide">
          <div className="panelHeader">
            <h2>AI Analyst</h2>
            <span>{analysis?.dataQuality ?? "mock-ready"}</span>
          </div>
          {analysis ? (
            <div className="analysis">
              <h3>{analysis.symbol}</h3>
              <p>{analysis.summary}</p>
              <ul>
                {analysis.risks.map((risk) => (
                  <li key={risk}>{risk}</li>
                ))}
              </ul>
              <small>{analysis.disclaimer}</small>
            </div>
          ) : (
            <p className="empty">Select a stock and generate an AI analysis.</p>
          )}
        </div>
      </section>
    </main>
  );
}

createRoot(document.getElementById("root")!).render(<App />);

