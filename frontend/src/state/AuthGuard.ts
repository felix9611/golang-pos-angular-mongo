// src/app/guards/auth.guard.ts
import { Injectable } from '@angular/core'
import {
  CanActivate,
  Router,
} from '@angular/router'
import { UserStoreService } from './user.service'

@Injectable({
  providedIn: 'root',
})
export class AuthGuard implements CanActivate {
  constructor(private userStoreService: UserStoreService, private router: Router) {}

  async canActivate(): Promise<boolean> {
    const ok = await this.userStoreService.isAuthenticated()
    if (!ok) {
      this.router.navigate(['/login'])
      return false
    }
    return true
  }
}

