import { LocalizedError } from "../../utils/errors";
// IndexedDB 打开与通用读写：无第三方依赖，所有仓储逻辑都基于这里的原语。

export const DB_NAME = "todoflow-web";
export const DB_VERSION = 2;

export type StoreName =
  | "tasks"
  | "lists"
  | "tags"
  | "settings"
  | "outbox"
  | "meta"
  | "reminders"
  | "habits"
  | "habitLogs"
  | "focusSessions"
  | "sections";

interface StoreSpec {
  name: StoreName;
  keyPath: string;
  indexes?: Array<{ name: string; keyPath: string }>;
}

const STORES: StoreSpec[] = [
  {
    name: "tasks",
    keyPath: "id",
    indexes: [
      { name: "listId", keyPath: "listId" },
      { name: "parentId", keyPath: "parentId" },
      { name: "status", keyPath: "status" },
      { name: "updatedAt", keyPath: "updatedAt" },
    ],
  },
  { name: "lists", keyPath: "id", indexes: [{ name: "kind", keyPath: "kind" }] },
  { name: "tags", keyPath: "id", indexes: [{ name: "name", keyPath: "name" }] },
  { name: "settings", keyPath: "key" },
  { name: "outbox", keyPath: "mutationId", indexes: [{ name: "createdAt", keyPath: "createdAt" }] },
  { name: "meta", keyPath: "key" },
  { name: "reminders", keyPath: "id", indexes: [{ name: "taskId", keyPath: "taskId" }] },
  { name: "habits", keyPath: "id" },
  { name: "habitLogs", keyPath: "id", indexes: [{ name: "habitId", keyPath: "habitId" }] },
  { name: "focusSessions", keyPath: "id" },
  { name: "sections", keyPath: "id", indexes: [{ name: "listId", keyPath: "listId" }] },
];

let dbPromise: Promise<IDBDatabase> | null = null;

/** 打开数据库并创建缺失的对象仓库（版本 1）。 */
export function openDb(): Promise<IDBDatabase> {
  if (dbPromise) return dbPromise;
  dbPromise = new Promise<IDBDatabase>((resolve, reject) => {
    if (typeof indexedDB === "undefined") {
      reject(new LocalizedError("storageUnsupported"));
      return;
    }
    const request = indexedDB.open(DB_NAME, DB_VERSION);
    request.onupgradeneeded = () => {
      const db = request.result;
      for (const spec of STORES) {
        const store = db.objectStoreNames.contains(spec.name)
          ? request.transaction!.objectStore(spec.name)
          : db.createObjectStore(spec.name, { keyPath: spec.keyPath });
        for (const index of spec.indexes ?? []) {
          if (!store.indexNames.contains(index.name)) {
            store.createIndex(index.name, index.keyPath, { unique: false });
          }
        }
      }
    };
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error ?? new LocalizedError("storageOpenFailed"));
    request.onblocked = () => reject(new LocalizedError("storageBusy"));
  });
  return dbPromise;
}

function asPromise<T>(request: IDBRequest<T>): Promise<T> {
  return new Promise<T>((resolve, reject) => {
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error ?? new LocalizedError("storageReadFailed"));
  });
}

/** 读取整个对象仓库。 */
export async function getAll<T>(store: StoreName): Promise<T[]> {
  const db = await openDb();
  const tx = db.transaction(store, "readonly");
  return asPromise<T[]>(tx.objectStore(store).getAll() as IDBRequest<T[]>);
}

/** 按主键读取单条记录。 */
export async function getRecord<T>(store: StoreName, key: string): Promise<T | undefined> {
  const db = await openDb();
  const tx = db.transaction(store, "readonly");
  return asPromise<T | undefined>(tx.objectStore(store).get(key) as IDBRequest<T | undefined>);
}

/** 统计记录数。 */
export async function countRecords(store: StoreName): Promise<number> {
  const db = await openDb();
  const tx = db.transaction(store, "readonly");
  return asPromise<number>(tx.objectStore(store).count());
}

/** 在一个读写事务中执行同步的 put/delete 组合，事务完成后再返回。 */
export function runWrite(
  stores: StoreName[],
  build: (tx: IDBTransaction) => void,
): Promise<void> {
  return openDb().then(
    (db) =>
      new Promise<void>((resolve, reject) => {
        const tx = db.transaction(stores, "readwrite");
        let settled = false;
        const fail = (error: unknown) => {
          if (settled) return;
          settled = true;
          reject(error instanceof Error ? error : new Error(String(error)));
        };
        tx.oncomplete = () => {
          if (settled) return;
          settled = true;
          resolve();
        };
        tx.onabort = () => fail(tx.error ?? new LocalizedError("storageAborted"));
        tx.onerror = () => fail(tx.error ?? new LocalizedError("storageTransactionFailed"));
        try {
          build(tx);
        } catch (err) {
          try {
            tx.abort();
          } catch {
            // 事务可能已结束，忽略。
          }
          fail(err);
        }
      }),
  );
}

export async function putRecord<T>(store: StoreName, value: T): Promise<void> {
  await runWrite([store], (tx) => {
    tx.objectStore(store).put(value);
  });
}

export async function putRecords<T>(store: StoreName, values: T[]): Promise<void> {
  if (values.length === 0) return;
  await runWrite([store], (tx) => {
    const target = tx.objectStore(store);
    for (const value of values) target.put(value);
  });
}

export async function deleteRecord(store: StoreName, key: string): Promise<void> {
  await runWrite([store], (tx) => {
    tx.objectStore(store).delete(key);
  });
}

export async function clearStore(store: StoreName): Promise<void> {
  await runWrite([store], (tx) => {
    tx.objectStore(store).clear();
  });
}