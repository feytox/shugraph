import type { Group } from '@/api/client';
import { RiskPartsTable, SchemeDisclosure, type RiskRow } from './ExplanationParts';

type ChainFeatures = NonNullable<Group['features']['chain']>;
type ChainRisk = NonNullable<Group['risk_parts']['chain']>;

const summaryLead = 'Деньги быстро прошли через цепочку посредников.';

const summaryDetails =
  'Сама по себе цепочка переводов бывает и у обычного бизнеса — например, у посредников или агентов. Но когда деньги почти без потерь проходят всю цепочку за короткое время, это похоже на транзит: так прогоняют средства через промежуточные счета, чтобы запутать след и затруднить блокировку. Стоит проверить, не связаны ли участники цепочки между собой.';

export function ChainSummary() {
  return <SchemeDisclosure lead={summaryLead} details={summaryDetails} />;
}

export function ChainRiskParts({
  features,
  risk,
  spanMinutes,
  titleId,
}: {
  features: ChainFeatures;
  risk: ChainRisk;
  spanMinutes: number;
  titleId: string;
}) {
  const rows: readonly RiskRow[] = [
    { key: 'scheme', label: 'Схема «цепочка»', points: risk.scheme },
    { key: 'speed', label: `Скорость, ${spanMinutes} мин`, points: risk.speed },
    { key: 'hops', label: `Переводов в цепочке, ${features.hops_count}`, points: risk.hops },
    {
      key: 'preserved',
      label: `Дошло до конца цепочки, ${features.preserved_percent}%`,
      points: risk.preserved,
    },
  ];

  return <RiskPartsTable rows={rows} titleId={titleId} />;
}
