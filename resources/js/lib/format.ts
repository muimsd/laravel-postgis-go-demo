import type { OrderStatus } from '@/types';

const euros = new Intl.NumberFormat('en-IE', { style: 'currency', currency: 'EUR' });
const oneDecimal = new Intl.NumberFormat('en-IE', { maximumFractionDigits: 1 });

export const money = (cents: number) => euros.format(cents / 100);
export const fee = (cents: number) => (cents === 0 ? 'Free delivery' : `${money(cents)} delivery`);
export const openOrders = (count: number) =>
    count === 0 ? 'No open orders' : count === 1 ? '1 open order' : `${count} open orders`;
export const distance = (metres: number) =>
    metres < 950 ? `${Math.round(metres / 10) * 10} m` : `${oneDecimal.format(metres / 1000)} km`;
export const area = (squareMetres: number) => `${oneDecimal.format(squareMetres / 1_000_000)} km²`;
export const time = (iso: string) => new Date(iso).toLocaleString('en-IE', { dateStyle: 'medium', timeStyle: 'short' });

export const statuses: Record<OrderStatus, string> = {
    placed: 'Placed',
    on_the_way: 'On the way',
    delivered: 'Delivered',
    cancelled: 'Cancelled',
};
