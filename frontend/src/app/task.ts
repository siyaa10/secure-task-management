
import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

const API_URL = 'http://localhost:8080/api/tasks';

export interface Task {
  id: number;
  title: string;
  description: string;
  status: 'Pending' | 'In Progress' | 'Completed';
  created_at: string;
  created_by?: number;
}

@Injectable({
  providedIn: 'root'
})
export class TaskService {
  private http = inject(HttpClient);

  getTasks(): Observable<Task[]> {
    return this.http.get<Task[]>(API_URL);
  }

  createTask(data: Partial<Task>): Observable<Task> {
    return this.http.post<Task>(API_URL, data);
  }

  updateTask(id: number, data: Partial<Task>): Observable<Task> {
    return this.http.put<Task>(`${API_URL}/${id}`, data);
  }

  deleteTask(id: number): Observable<any> {
    return this.http.delete(`${API_URL}/${id}`);
  }

  getAdminTasks(): Observable<Task[]> {
    return this.http.get<Task[]>('http://localhost:8080/api/admin/tasks');
  }
}
