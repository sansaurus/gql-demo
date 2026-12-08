import { Component, OnDestroy, OnInit, inject, signal } from '@angular/core';
import { HttpErrorResponse } from '@angular/common/http';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { GraphqlService } from './graphql.service';

interface Person {
  id: number;
  name: string;
  phone: string;
  address: string;
  email: string;
  createdAt: string;
}

const LIST_QUERY = `
  query {
    people { id name phone address email createdAt }
  }
`;

const CREATE_MUTATION = `
  mutation CreatePerson($name: String!, $phone: String!, $address: String, $email: String) {
    createPerson(name: $name, phone: $phone, address: $address, email: $email) {
      id name phone address email createdAt
    }
  }
`;

const DELETE_MUTATION = `
  mutation DeletePerson($id: Int!) {
    deletePerson(id: $id)
  }
`;

@Component({
  selector: 'app-root',
  imports: [ReactiveFormsModule],
  templateUrl: './app.html',
  styleUrl: './app.css',
})
export class App implements OnInit, OnDestroy {
  private fb = inject(FormBuilder);
  private gql = inject(GraphqlService);
  private messageTimer: ReturnType<typeof setTimeout> | null = null;

  form = this.fb.nonNullable.group({
    name: ['', Validators.required],
    phone: ['', [Validators.required, Validators.pattern(/^[0-9+\-\s]{6,15}$/)]],
    address: [''],
    email: ['', Validators.email],
  });

  people = signal<Person[]>([]);
  saving = signal(false);
  deletingId = signal<number | null>(null);
  message = signal('');
  error = signal('');

  ngOnInit() {
    this.loadPeople();
  }

  ngOnDestroy() {
    if (this.messageTimer) {
      clearTimeout(this.messageTimer);
    }
  }

  loadPeople() {
    this.gql.request<{ people: Person[] }>(LIST_QUERY).subscribe({
      next: (data) => this.people.set(data.people ?? []),
      error: (err) => this.error.set(this.readError(err)),
    });
  }

  submit() {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    this.saving.set(true);
    this.message.set('');
    this.error.set('');

    this.gql
      .request<{ createPerson: Person }>(CREATE_MUTATION, this.form.getRawValue())
      .subscribe({
        next: (data) => {
          this.showTemporaryMessage(`Saved ${data.createPerson.name} to the database.`);
          this.form.reset();
          this.saving.set(false);
          this.loadPeople();
        },
        error: (err) => {
          this.error.set(this.readError(err));
          this.saving.set(false);
        },
      });
  }

  deletePerson(person: Person) {
    if (!window.confirm(`Delete ${person.name}? This cannot be undone.`)) {
      return;
    }

    this.deletingId.set(person.id);
    this.message.set('');
    this.error.set('');

    this.gql
      .request<{ deletePerson: boolean }>(DELETE_MUTATION, { id: person.id })
      .subscribe({
        next: (data) => {
          if (!data.deletePerson) {
            this.error.set(`${person.name} was not found and could not be deleted.`);
            this.deletingId.set(null);
            return;
          }
          this.showTemporaryMessage(`Deleted ${person.name}.`);
          this.deletingId.set(null);
          this.loadPeople();
        },
        error: (err) => {
          this.error.set(this.readError(err));
          this.deletingId.set(null);
        },
      });
  }

  // True when a field was touched and is invalid, so we can show a hint.
  showError(field: 'name' | 'phone' | 'email') {
    const c = this.form.controls[field];
    return c.invalid && c.touched;
  }

  private showTemporaryMessage(text: string) {
    if (this.messageTimer) {
      clearTimeout(this.messageTimer);
    }

    this.message.set(text);
    this.messageTimer = setTimeout(() => {
      this.message.set('');
      this.messageTimer = null;
    }, 3500);
  }

  private readError(err: unknown): string {
    if (err instanceof HttpErrorResponse) {
      return 'Could not reach the backend. Is the Go server running?';
    }
    return err instanceof Error ? err.message : 'Something went wrong.';
  }
}