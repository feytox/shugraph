import type { Group } from '@/api/client';
import { RiskPartsTable, SchemeDisclosure, type RiskRow } from './ExplanationParts';

type FarmFeatures = NonNullable<Group['features']['farm']>;
type FarmRisk = NonNullable<Group['risk_parts']['farm']>;

const detailsWithCollector =
  'Один телефон на несколько клиентов сам по себе не доказывает схему — он бывает у семьи или в офисе. Но несколько клиентов с одного устройства и общий получатель денег — повод проверить версию фермы: возможно, это подставные клиенты, которые дробят суммы и обходят лимиты. Наблюдаемый общий получатель средств усиливает подозрение.';

const detailsWithoutCollector =
  'Один телефон на несколько клиентов сам по себе не доказывает схему — он бывает у семьи или в офисе. Но несколько клиентов с одного устройства — повод проверить версию фермы: возможно, это подставные клиенты, которые дробят суммы и обходят лимиты. Стоит проверить, не управляет ли счетами один человек и не связаны ли владельцы между собой.';

export function FarmSummary({ features, risk }: { features: FarmFeatures; risk: FarmRisk }) {
  return (
    <SchemeDisclosure
      lead={`С одного устройства заходили в личный кабинет разные клиенты (всего ${features.clients_count}).`}
      details={risk.collector > 0 ? detailsWithCollector : detailsWithoutCollector}
    />
  );
}

export function FarmRiskParts({
  features,
  risk,
  spanMinutes,
  titleId,
}: {
  features: FarmFeatures;
  risk: FarmRisk;
  spanMinutes: number;
  titleId: string;
}) {
  const rows: readonly RiskRow[] = [
    { key: 'scheme', label: 'Схема «ферма»', points: risk.scheme },
    { key: 'speed', label: `Скорость, ${spanMinutes} мин`, points: risk.speed },
    {
      key: 'clients',
      label: `Клиентов на устройстве, ${features.clients_count}`,
      points: risk.clients,
    },
    {
      key: 'collector',
      label: `Общий счёт для вывода, ${risk.collector > 0 ? 'есть' : 'нет'}`,
      points: risk.collector,
    },
  ];

  return <RiskPartsTable rows={rows} titleId={titleId} />;
}
