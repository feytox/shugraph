import type { Group } from '@/api/client';
import { RiskPartsTable, SchemeDisclosure, type RiskRow } from './ExplanationParts';

type AddressFeatures = NonNullable<Group['features']['address']>;
type AddressRisk = NonNullable<Group['risk_parts']['address']>;

const summaryLead =
  'С одного сетевого адреса заходили в личный кабинет разные клиенты с разных устройств.';

const summaryDetails =
  'Общий адрес сам по себе не доказывает схему: это может быть публичный Wi-Fi или NAT провайдера. Но близкие по времени входы разных клиентов с одной точки и переводы на общего получателя — повод проверить версию схемы: возможно, за операциями стоит один координатор. Стоит проверить, не совпадают ли устройства и получатели средств у разных клиентов.';

export function AddressSummary() {
  return <SchemeDisclosure lead={summaryLead} details={summaryDetails} />;
}

export function AddressRiskParts({
  features,
  risk,
  spanMinutes,
  titleId,
}: {
  features: AddressFeatures;
  risk: AddressRisk;
  spanMinutes: number;
  titleId: string;
}) {
  const rows: readonly RiskRow[] = [
    { key: 'scheme', label: 'Схема «адрес»', points: risk.scheme },
    { key: 'speed', label: `Скорость, ${spanMinutes} мин`, points: risk.speed },
    {
      key: 'clients',
      label: `Клиентов на одном адресе, ${features.clients_count}`,
      points: risk.clients,
    },
    {
      key: 'devices',
      label: `Устройств на одном адресе, ${features.devices_count}`,
      points: risk.devices,
    },
    {
      key: 'burst',
      label: `Кучность первых входов, ${features.burst_minutes} мин`,
      points: risk.burst,
    },
  ];

  return <RiskPartsTable rows={rows} titleId={titleId} />;
}
