import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, map } from 'rxjs';

interface GraphqlResponse<T> {
  data?: T;
  errors?: { message: string }[];
}

@Injectable({ providedIn: 'root' })
export class GraphqlService {
  private http = inject(HttpClient);
  private url = 'http://localhost:8090/graphql';

  // Sends one GraphQL request. Works for both queries and mutations.
  request<T>(query: string, variables?: Record<string, unknown>): Observable<T> {
    return this.http.post<GraphqlResponse<T>>(this.url, { query, variables }).pipe(
      map((res) => {
        // GraphQL often returns HTTP 200 even when it failed, so check "errors".
        if (res.errors?.length) {
          throw new Error(res.errors[0].message);
        }
        return res.data as T;
      }),
    );
  }
}