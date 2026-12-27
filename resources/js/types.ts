import type { FeatureCollection, Point, Polygon } from 'geojson';

export interface Branch {
    id: number;
    name: string;
    address: string;
    location: Point;
}

export interface NearbyBranch extends Branch {
    distance: number;
}

export type ZoneMap = FeatureCollection<Polygon, { name: string; branch_id: number; fee_cents: number }>;

export interface Zone {
    id: number;
    branch_id: number;
    name: string;
    fee_cents: number;
    minimum_cents: number;
    area: Polygon;
}

export interface Offer {
    zone_id: number;
    branch_id: number;
    branch_name: string;
    branch_address: string;
    fee_cents: number;
    minimum_cents: number;
    open_orders: number;
    distance: number;
}

export interface Product {
    id: number;
    name: string;
    price_cents: number;
}

export type OrderStatus = 'placed' | 'on_the_way' | 'delivered' | 'cancelled';

export interface Order {
    id: number;
    token: string;
    status: OrderStatus;
    name: string;
    phone: string;
    address: string;
    subtotal_cents: number;
    fee_cents: number;
    location: Point;
    created_at: string;
    branch: Branch;
    items: { id: number; name: string; price_cents: number; quantity: number }[];
}

export interface Paginator<T> {
    data: T[];
    total: number;
    prev_page_url: string | null;
    next_page_url: string | null;
}
