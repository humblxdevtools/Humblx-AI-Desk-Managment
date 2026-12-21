// Item helpers shared by the caller chat, the caller request library and the desk request cards. An item with a
// captured quantity reads "2 × Towel"; an item whose quantity the caller never stated reads just "Towel", so a
// missing count is never invented on a card.
export function ticketItems(ticket) {
  return (ticket?.tasks || []).flatMap((task) => task.items || []);
}

export function formatItemLine(item) {
  if (!item) return '';
  const name = item.name || item.item_code || 'item';
  const quantity = item.quantity;
  if (quantity === null || quantity === undefined || quantity === '') return name;
  const number = Number(quantity);
  if (!Number.isFinite(number) || number <= 0) return name;
  const shown = Number.isInteger(number) ? String(number) : String(Math.round(number * 100) / 100);
  return `${shown} × ${name}`;
}

export function itemsLine(items) {
  return (items || []).map(formatItemLine).filter(Boolean).join(' · ');
}
