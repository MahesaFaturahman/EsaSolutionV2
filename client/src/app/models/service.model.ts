export interface Service {
    id: number;
    name: string;
    description: string;
    price: number;
    duration: string; // e.g., "1 hour", "30 minutes"
    createdAt: Date;
    updatedAt: Date;
}