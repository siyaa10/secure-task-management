import {
  Component,
  OnInit,
  inject,
  ChangeDetectorRef
} from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { AuthService } from './auth';
import { TaskService, Task } from './task';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './app.html',
  styleUrl: './app.scss'
})
export class App implements OnInit {
  private auth = inject(AuthService);
  private taskService = inject(TaskService);
  private cdr = inject(ChangeDetectorRef);

  isLoggedIn = false;
  isRegister = false;
  isAdmin = false;
  loading = false;
  error = '';
  success = '';

  name = '';
  email = '';
  password = '';

  tasks: Task[] = [];
  showForm = false;
  editingId: number | null = null;

  taskTitle = '';
  taskDescription = '';
  taskStatus: Task['status'] = 'Pending';

  ngOnInit(): void {
    this.isLoggedIn = this.auth.isLoggedIn();

    if (this.isLoggedIn) {
  this.email = this.auth.getEmail();
  this.isAdmin = this.auth.getRole() === 'admin';
  this.loadTasks();
}
  }

  switchMode(): void {
    this.isRegister = !this.isRegister;
    this.error = '';
    this.success = '';
  }

  

submitAuth(): void {
  this.error = '';
  this.success = '';
  this.loading = true;
  this.cdr.detectChanges();

  const registering = this.isRegister;

  const request = registering
    ? this.auth.register({
        name: this.name,
        email: this.email,
        password: this.password
      })
    : this.auth.login({
        email: this.email,
        password: this.password
      });

  request.subscribe({
    next: () => {
      this.loading = false;

      if (registering) {
        this.isRegister = false;
        this.password = '';
        this.name = '';
        this.email = '';
        this.success = 'Account created successfully! Please sign in.';
      } else {
        this.isLoggedIn = true;
        this.isAdmin = this.auth.getRole() === 'admin';
        this.loadTasks();
      }

      this.cdr.detectChanges();
    },
    error: (err) => {
      this.loading = false;
      this.error =
        err.error?.error || 'Authentication failed. Please try again.';
      this.cdr.detectChanges();
    }
  });
}



  
loadTasks(): void {
  const request = this.isAdmin
    ? this.taskService.getAdminTasks()
    : this.taskService.getTasks();

  request.subscribe({
    next: (data) => {
      this.tasks = data || [];
      this.cdr.detectChanges();
    },
    error: () => {
      this.error = 'Unable to load tasks.';
      this.cdr.detectChanges();
    }
  });
}


  openCreate(): void {
    this.editingId = null;
    this.taskTitle = '';
    this.taskDescription = '';
    this.taskStatus = 'Pending';
    this.showForm = true;
    this.error = '';
  }

  openEdit(task: Task): void {
    this.editingId = task.id;
    this.taskTitle = task.title;
    this.taskDescription = task.description || '';
    this.taskStatus = task.status;
    this.showForm = true;
    this.error = '';
  }

  saveTask(): void {
    if (!this.taskTitle.trim()) {
      this.error = 'Please enter a task title.';
      return;
    }

    const data = {
      title: this.taskTitle.trim(),
      description: this.taskDescription.trim(),
      status: this.taskStatus
    };

    const request = this.editingId
      ? this.taskService.updateTask(this.editingId, data)
      : this.taskService.createTask(data);

    request.subscribe({
      next: () => {
        this.showForm = false;
        this.success = this.editingId ? 'Task updated successfully.' : 'Task created successfully.';
        this.loadTasks();
      },
      error: (err) => this.error = err.error?.error || 'Unable to save task.'
    });
  }

  deleteTask(id: number): void {
    if (!confirm('Are you sure you want to delete this task?')) return;

    this.taskService.deleteTask(id).subscribe({
      next: () => {
        this.success = 'Task deleted successfully.';
        this.loadTasks();
      },
      error: (err) => this.error = err.error?.error || 'Unable to delete task.'
    });
  }

  logout(): void {
    this.auth.logout();
    this.isLoggedIn = false;
    this.isAdmin = false;
    this.tasks = [];
    this.password = '';
    this.success = '';
    this.error = '';
  }

  get completedCount(): number {
    return this.tasks.filter(t => t.status === 'Completed').length;
  }

  get pendingCount(): number {
    return this.tasks.filter(t => t.status === 'Pending').length;
  }

  get progressCount(): number {
    return this.tasks.filter(t => t.status === 'In Progress').length;
  }
}
