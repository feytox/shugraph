import type { Group, GroupItem } from '@/api/client';

export type RiskRow = {
  readonly key: string;
  readonly label: string;
  readonly points: number;
};

export type SchemeBreakdown = {
  readonly lead: string;
  readonly details: string;
  readonly rows: readonly RiskRow[];
};

export type SchemeExplanation = {
  readonly clientsCount?: number;
  readonly breakdown?: SchemeBreakdown;
};

const farmDetailsWithCollector =
  'Один телефон на несколько клиентов сам по себе не доказывает схему — он бывает у семьи или в офисе. Но несколько клиентов с одного устройства и общий получатель денег — повод проверить версию фермы: возможно, это подставные клиенты, которые дробят суммы и обходят лимиты. Наблюдаемый общий получатель средств усиливает подозрение.';

const farmDetailsWithoutCollector =
  'Один телефон на несколько клиентов сам по себе не доказывает схему — он бывает у семьи или в офисе. Но несколько клиентов с одного устройства — повод проверить версию фермы: возможно, это подставные клиенты, которые дробят суммы и обходят лимиты. Стоит проверить, не управляет ли счетами один человек и не связаны ли владельцы между собой.';

const addressLead =
  'С одного сетевого адреса заходили в личный кабинет разные клиенты с разных устройств.';

const addressDetails =
  'Общий адрес сам по себе не доказывает схему: это может быть публичный Wi-Fi или NAT провайдера. Но близкие по времени входы разных клиентов с одной точки и переводы на общего получателя — повод проверить версию схемы: возможно, за операциями стоит один координатор. Стоит проверить, не совпадают ли устройства и получатели средств у разных клиентов.';

const chainLead = 'Деньги быстро прошли через цепочку посредников.';

const chainDetails =
  'Сама по себе цепочка переводов бывает и у обычного бизнеса — например, у посредников или агентов. Но когда деньги почти без потерь проходят всю цепочку за короткое время, это похоже на транзит: так прогоняют средства через промежуточные счета, чтобы запутать след и затруднить блокировку. Стоит проверить, не связаны ли участники цепочки между собой.';

const ringLead =
  'Деньги перемещались по кругу между счетами участников и вернулись на стартовый счёт.';

const ringDetails =
  'Возврат денег на стартовый счёт бывает и у обычных переводов между своими счетами. Но когда средства ходят по замкнутому кругу между несколькими участниками, это похоже на циклическую схему: так создают видимость оборота в выписке или запутывают след транзакций. Стоит проверить, не связаны ли участники кольца между собой.';

function buildFarmExplanation(group: Group): SchemeExplanation {
  const features = group.features.farm;
  const risk = group.risk_parts.farm;
  const clientsCount = features?.clients_count;
  if (!features || !risk) {
    return { clientsCount };
  }

  return {
    clientsCount,
    breakdown: {
      lead: `С одного устройства заходили в личный кабинет разные клиенты (всего ${features.clients_count}).`,
      details: risk.collector > 0 ? farmDetailsWithCollector : farmDetailsWithoutCollector,
      rows: [
        { key: 'scheme', label: 'Схема «ферма»', points: risk.scheme },
        { key: 'speed', label: `Скорость, ${group.features.span_minutes} мин`, points: risk.speed },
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
      ],
    },
  };
}

function buildAddressExplanation(group: Group): SchemeExplanation {
  const features = group.features.address;
  const risk = group.risk_parts.address;
  const clientsCount = features?.clients_count;
  if (!features || !risk) {
    return { clientsCount };
  }

  return {
    clientsCount,
    breakdown: {
      lead: addressLead,
      details: addressDetails,
      rows: [
        { key: 'scheme', label: 'Схема «адрес»', points: risk.scheme },
        { key: 'speed', label: `Скорость, ${group.features.span_minutes} мин`, points: risk.speed },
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
      ],
    },
  };
}

function buildChainExplanation(group: Group): SchemeExplanation {
  const features = group.features.chain;
  const risk = group.risk_parts.chain;
  if (!features || !risk) {
    return {};
  }

  return {
    breakdown: {
      lead: chainLead,
      details: chainDetails,
      rows: [
        { key: 'scheme', label: 'Схема «цепочка»', points: risk.scheme },
        { key: 'speed', label: `Скорость, ${group.features.span_minutes} мин`, points: risk.speed },
        { key: 'hops', label: `Переводов в цепочке, ${features.hops_count}`, points: risk.hops },
        {
          key: 'preserved',
          label: `Дошло до конца цепочки, ${features.preserved_percent}%`,
          points: risk.preserved,
        },
      ],
    },
  };
}

function buildRingExplanation(group: Group): SchemeExplanation {
  const features = group.features.ring;
  const risk = group.risk_parts.ring;
  if (!features || !risk) {
    return {};
  }

  return {
    breakdown: {
      lead: ringLead,
      details: ringDetails,
      rows: [
        { key: 'scheme', label: 'Схема «кольцо»', points: risk.scheme },
        { key: 'speed', label: `Скорость, ${group.features.span_minutes} мин`, points: risk.speed },
        { key: 'rounds', label: `Кругов в кольце, ${features.rounds_count}`, points: risk.rounds },
        {
          key: 'accounts',
          label: `Счетов в кольце, ${group.features.accounts_count}`,
          points: risk.accounts,
        },
        {
          key: 'preserved',
          label: `Вернулось на стартовый счёт, ${features.preserved_percent}%`,
          points: risk.preserved,
        },
      ],
    },
  };
}

const schemeExplanationBuilders: Record<GroupItem['scheme'], (group: Group) => SchemeExplanation> =
  {
    farm: buildFarmExplanation,
    address: buildAddressExplanation,
    chain: buildChainExplanation,
    ring: buildRingExplanation,
  };

export function getSchemeExplanation(group: Group): SchemeExplanation {
  return schemeExplanationBuilders[group.scheme](group);
}
