// One record per local administrator in this browser. The wrapping key is
// non-exportable. As with any browser secret, trusted same-origin code can use it.
interface Entry {
  key: CryptoKey;
  iv: Uint8Array<ArrayBuffer>;
  ciphertext: ArrayBuffer;
  account: string;
}
async function record(id: string, value?: Entry | null): Promise<Entry | undefined> {
  if (!id || !window.isSecureContext || !window.indexedDB) throw Error('此浏览器无法安全保存令牌');
  const db = await new Promise<IDBDatabase>((resolve, reject) => {
    const request = indexedDB.open('xhfs-plugin-reviews', 1);
    request.onupgradeneeded = () => request.result.createObjectStore('github');
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  });
  try {
    return await new Promise<Entry | undefined>((resolve, reject) => {
      const tx = db.transaction('github', value === undefined ? 'readonly' : 'readwrite');
      const store = tx.objectStore('github');
      const req = value === undefined ? store.get(id) : value === null ? store.delete(id) : store.put(value, id);
      tx.oncomplete = () => resolve(value === undefined ? req.result : undefined);
      tx.onabort = () => reject(tx.error);
    });
  } finally {
    db.close();
  }
}
export async function saveCredential(id: string, token: string, account: string) {
  const key = await crypto.subtle.generateKey({ name: 'AES-GCM', length: 256 }, false, ['encrypt', 'decrypt']);
  const iv = crypto.getRandomValues(new Uint8Array(12));
  const ciphertext = await crypto.subtle.encrypt(
    { name: 'AES-GCM', iv, additionalData: new TextEncoder().encode(id) },
    key,
    new TextEncoder().encode(token),
  );
  await record(id, { key, iv, ciphertext, account });
}
export async function credentialOwner(id: string) {
  return (await record(id))?.account;
}
export async function unlockCredential(id: string) {
  const entry = await record(id);
  if (!entry) return '';
  const bytes = await crypto.subtle.decrypt(
    { name: 'AES-GCM', iv: entry.iv, additionalData: new TextEncoder().encode(id) },
    entry.key,
    entry.ciphertext,
  );
  return new TextDecoder().decode(bytes);
}
export async function forgetCredential(id: string) {
  await record(id, null);
}
