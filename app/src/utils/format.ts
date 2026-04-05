/** Format paisa amount to NPR display string */
export function formatNPR(paisa: number): string {
  const rupees = Math.abs(paisa) / 100;
  const formatted = rupees.toLocaleString('en-NP', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
  return paisa < 0 ? `-Rs. ${formatted}` : `Rs. ${formatted}`;
}

/** Format paisa to short NPR (no decimals for round amounts) */
export function formatNPRShort(paisa: number): string {
  const rupees = Math.abs(paisa) / 100;
  if (rupees % 1 === 0) {
    return paisa < 0
      ? `-Rs. ${rupees.toLocaleString()}`
      : `Rs. ${rupees.toLocaleString()}`;
  }
  return formatNPR(paisa);
}

/** Format unix timestamp to readable date */
export function formatDate(timestamp: number | string): string {
  const date =
    typeof timestamp === 'number'
      ? new Date(timestamp * 1000)
      : new Date(timestamp);
  return date.toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
  });
}

/** Format unix timestamp to readable date+time */
export function formatDateTime(timestamp: number | string): string {
  const date =
    typeof timestamp === 'number'
      ? new Date(timestamp * 1000)
      : new Date(timestamp);
  return date.toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

/** Format card UID to display (last 4 chars) */
export function formatCardUID(uid: string): string {
  return uid.length > 4 ? `••••${uid.slice(-4).toUpperCase()}` : uid.toUpperCase();
}

/** Get transaction type label */
export function txnTypeLabel(type: number | string): string {
  if (typeof type === 'number') {
    switch (type) {
      case 0x01: return 'Purchase';
      case 0x02: return 'Top-up';
      case 0x03: return 'Refund';
      default: return 'Unknown';
    }
  }
  switch (type) {
    case 'debit': return 'Purchase';
    case 'credit': return 'Top-up';
    case 'refund': return 'Refund';
    default: return type;
  }
}

/** Get card type name from byte */
export function cardTypeName(type: number): string {
  switch (type) {
    case 0x01: return 'General';
    case 0x02: return 'Student';
    case 0x03: return 'Senior';
    default: return 'Unknown';
  }
}

/** Time ago string */
export function timeAgo(timestamp: number | string): string {
  const date =
    typeof timestamp === 'number'
      ? new Date(timestamp * 1000)
      : new Date(timestamp);
  const seconds = Math.floor((Date.now() - date.getTime()) / 1000);

  if (seconds < 60) return 'just now';
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m ago`;
  if (seconds < 86400) return `${Math.floor(seconds / 3600)}h ago`;
  if (seconds < 604800) return `${Math.floor(seconds / 86400)}d ago`;
  return formatDate(timestamp);
}
