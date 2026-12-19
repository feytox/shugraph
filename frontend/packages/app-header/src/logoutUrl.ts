const stagePrefix = /^pr-\d+\./;
const hostsWithoutAuthelia = /(^|\.)localhost$|^127\.0\.0\.1$/;

export function logoutUrl({ hostname, origin }: Pick<Location, 'hostname' | 'origin'>) {
  if (hostsWithoutAuthelia.test(hostname)) return undefined;

  const url = new URL(`https://auth.${hostname.replace(stagePrefix, '')}/logout`);
  url.searchParams.set('rd', `${origin}/`);
  return url.href;
}
