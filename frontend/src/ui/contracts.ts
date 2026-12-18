// Service validators throw translated messages. TDesign expects an explicit outcome.
export function validationRule(check: (rule: unknown, value: any) => unknown) {
  return async (value: unknown) => {
    try {
      const result = await check(undefined, value);
      return result === undefined ? true : result;
    } catch (error) {
      return { result: false, message: error instanceof Error ? error.message : String(error) };
    }
  };
}

export interface TablePaginationConfig {
  total?: number;
  current?: number;
  pageSize?: number;
  showSizeChanger?: boolean;
}

export function tablePage<T>(rows: T[], pager?: TablePaginationConfig | false) {
  if (!pager) return rows;
  const { current = 1, pageSize = 10, total = rows.length } = pager;
  if (total > rows.length || rows.length <= pageSize) return rows;
  return rows.slice((current - 1) * pageSize, current * pageSize);
}

export interface UploadRequestOption {
  file: File;
  onSuccess?: (result: unknown, file?: File) => void;
  onError?: (error: Error) => void;
}
