import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { Portfolio } from '../models/portfolio.model';

@Injectable({
  providedIn: 'root'
})
export class PortfolioService {
  private apiUrl = 'https://api.example.com/portfolio'; // Replace with your API endpoint

  constructor(private http: HttpClient) { }

  getPortfolioItems(): Observable<Portfolio[]> {
    return this.http.get<Portfolio[]>(this.apiUrl);
  }

  getPortfolioItem(id: number): Observable<Portfolio> {
    return this.http.get<Portfolio>(`${this.apiUrl}/${id}`);
  }

  addPortfolioItem(item: Portfolio): Observable<Portfolio> {
    return this.http.post<Portfolio>(this.apiUrl, item);
  }

  updatePortfolioItem(id: number, item: Portfolio): Observable<Portfolio> {
    return this.http.put<Portfolio>(`${this.apiUrl}/${id}`, item);
  }

  deletePortfolioItem(id: number): Observable<void> {
    return this.http.delete<void>(`${this.apiUrl}/${id}`);
  }
}