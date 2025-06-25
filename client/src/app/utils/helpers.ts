// This file contains helper functions used in the application.

export function formatDate(date: Date): string {
    const options: Intl.DateTimeFormatOptions = { year: 'numeric', month: 'long', day: 'numeric' };
    return date.toLocaleDateString(undefined, options);
}

export function capitalizeFirstLetter(string: string): string {
    return string.charAt(0).toUpperCase() + string.slice(1);
}

export function generateUniqueId(): string {
    return 'id-' + Math.random().toString(36).substr(2, 16);
}

export function isEmpty(obj: object): boolean {
    return Object.keys(obj).length === 0;
}