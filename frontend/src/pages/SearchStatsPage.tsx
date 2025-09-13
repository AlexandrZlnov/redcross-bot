import { useEffect, useState } from 'react';
import Table from '../components/Table';
import { getTopQueries, getWorstQueries } from '../services/stats.service';
import type { SearchQueryStat } from '../types/stats';

export default function SearchStatsPage() {
  const [top, setTop] = useState<SearchQueryStat[]>([]);
  const [worst, setWorst] = useState<SearchQueryStat[]>([]);

  useEffect(() => {
    (async () => {
      const topRes = await getTopQueries();
      const worstRes = await getWorstQueries();

      // добавляем id, чтобы Table не ругался
      setTop(topRes.map((q, idx) => ({ ...q, id: q.QueryText || String(idx) })));
      setWorst(worstRes.map((q, idx) => ({ ...q, id: q.QueryText || String(idx) })));
    })();
  }, []);

  const formatDate = (iso: string) =>
    new Date(iso).toLocaleString('ru-RU', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });

  const formatNumber = (n: number) => n.toFixed(2);

  const columns = [
    { key: 'QueryText', label: 'Запрос' },
    { key: 'Count', label: 'Кол-во' },
    {
      key: 'AvgResults',
      label: 'Среднее кол-во результатов',
      render: (row: SearchQueryStat) => formatNumber(row.AvgResults),
    },
    {
      key: 'LastUsed',
      label: 'Последний раз использован',
      render: (row: SearchQueryStat) => formatDate(row.LastUsed),
    },
  ] as const satisfies {
    key: keyof SearchQueryStat;
    label: string;
    render?: (row: SearchQueryStat) => React.ReactNode;
  }[];

  return (
    <div className="space-y-8">
      <h2 className="text-2xl font-bold">📊 Статистика поиска</h2>

      <div className="space-y-4">
        <h3 className="text-xl font-semibold">Топ запросов</h3>
        <Table<SearchQueryStat> columns={columns} rows={top} />
      </div>

      <div className="space-y-4">
        <h3 className="text-xl font-semibold">Худшие запросы</h3>
        <Table<SearchQueryStat> columns={columns} rows={worst} />
      </div>
    </div>
  );
}
