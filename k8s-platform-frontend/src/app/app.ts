import { Component, signal, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { HttpClient } from '@angular/common/http';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './app.html'
})
export class App {
  private http = inject(HttpClient);

  appName = signal('');
  language = signal('Java');
  environment = signal('Production');
  replicas = signal(3);
  database = signal(true);

  loading = signal(false);
  successMessage = signal('');
  errorMessage = signal('');

  onSubmit() {
    this.loading.set(true);
    this.successMessage.set('');
    this.errorMessage.set('');

    const payload = {
      appName: this.appName(),
      language: this.language(),
      environment: this.environment(),
      replicas: this.replicas(),
      database: this.database()
    };

    this.http.post<{ repoUrl: string }>('http://localhost:8080/api/v1/apps', payload).subscribe({
      next: (res) => {
        this.loading.set(false);
        this.successMessage.set(`Successfully initialized! Repository: ${res.repoUrl}`);
      },
      error: (err) => {
        this.loading.set(false);
        this.errorMessage.set(err.error?.error || 'Failed to provision application.');
      }
    });
  }
}