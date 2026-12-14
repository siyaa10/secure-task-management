
import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, tap } from 'rxjs';

const API_URL = 'http://localhost:8080/api/auth';

@Injectable({
  providedIn: 'root'
})
export class AuthService {
  private http = inject(HttpClient);

  register(data: {
    name: string;
    email: string;
    password: string;
  }): Observable<any> {
    return this.http.post(`${API_URL}/register`, data);
  }

  login(data: {
  email: string;
  password: string;
}): Observable<any> {
  return this.http.post<any>(`${API_URL}/login`, data).pipe(
    tap(response => {
      sessionStorage.setItem('token', response.token);
      sessionStorage.setItem('email', data.email);
    })
  );
}

  logout(): void {
  sessionStorage.removeItem('token');
  sessionStorage.removeItem('email');
}

  isLoggedIn(): boolean {
    return !!sessionStorage.getItem('token');
  }
  getEmail(): string {
  return sessionStorage.getItem('email') || '';
}

  getRole(): string {
    const token = sessionStorage.getItem('token');

    if (!token) return '';

    try {
      const payload = JSON.parse(atob(token.split('.')[1]));
      return payload.role || '';
    } catch {
      return '';
    }
  }
}
