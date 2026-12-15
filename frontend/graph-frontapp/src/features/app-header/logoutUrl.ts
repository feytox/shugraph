const stagePrefix = /^pr-\d+\./;

export function logoutUrl({ hostname, origin }: Pick<Location, 'hostname' | 'origin'>) {
  const url = new URL(`https://auth.${hostname.replace(stagePrefix, '')}/logout`);
  url.searchParams.set('rd', `${origin}/`);
  return url.href;
}
