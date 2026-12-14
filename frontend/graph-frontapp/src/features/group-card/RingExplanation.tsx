import type { Group } from '@/api/client';
import { RiskPartsTable, SchemeDisclosure, type RiskRow } from './ExplanationParts';

type RingFeatures = NonNullable<Group['features']['ring']>;
type RingRisk = NonNullable<Group['risk_parts']['ring']>;

const summaryLead =
  'Деньги перемещались по кругу между счетами участников и вернулись на стартовый счёт.';

const summaryDetails =
  'Возврат денег на стартовый счёт бывает и у обычных переводов между своими счетами. Но когда средства ходят по замкнутому кругу между несколькими участниками, это похоже на циклическую схему: так создают видимость оборота в выписке или запутывают след транзакций. Стоит проверить, не связаны ли участники кольца между собой.';

export function RingSummary() {
  return <SchemeDisclosure lead={summaryLead} details={summaryDetails} />;
}

export function RingRiskParts({
  features,
  risk,
  accountsCount,
  spanMinutes,
  titleId,
}: {
  features: RingFeatures;
  risk: RingRisk;
  accountsCount: number;
  spanMinutes: number;
  titleId: string;
}) {
  const rows: readonly RiskRow[] = [
    { key: 'scheme', label: 'Схема «кольцо»', points: risk.scheme },
    { key: 'speed', label: `Скорость, ${spanMinutes} мин`, points: risk.speed },
    { key: 'rounds', label: `Кругов в кольце, ${features.rounds_count}`, points: risk.rounds },
    { key: 'accounts', label: `Счетов в кольце, ${accountsCount}`, points: risk.accounts },
    {
      key: 'preserved',
      label: `Вернулось на стартовый счёт, ${features.preserved_percent}%`,
      points: risk.preserved,
    },
  ];

  return <RiskPartsTable rows={rows} titleId={titleId} />;
}
