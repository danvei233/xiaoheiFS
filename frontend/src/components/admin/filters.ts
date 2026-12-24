import dayjs, { type Dayjs } from 'dayjs';

/** Filter displayed records when the list endpoint only supports pagination. */
export function matchesRecord(
  filters: { keyword?: string; range?: Dayjs[] },
  values: unknown[],
  timestamp?: string,
) {
  const term = filters.keyword?.trim().toLowerCase();
  if (
    term &&
    !values.some((x) =>
      String(x ?? '')
        .toLowerCase()
        .includes(term),
    )
  )
    return false;
  const [start, end] = filters.range || [];
  if (!start || !end) return true;
  if (!timestamp) return false;
  const value = dayjs(timestamp);
  return value.isValid() && !value.isBefore(start, 'day') && !value.isAfter(end, 'day');
}
