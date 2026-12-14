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
    ['Схема «адрес»', risk.scheme],
    [`Скорость, ${spanMinutes} мин`, risk.speed],
    [`Клиентов на одном адресе, ${features.clients_count}`, risk.clients],
    [`Устройств на одном адресе, ${features.devices_count}`, risk.devices],
    [`Кучность первых входов, ${features.burst_minutes} мин`, risk.burst],
  ];

  return <RiskPartsTable rows={rows} titleId={titleId} />;
}
