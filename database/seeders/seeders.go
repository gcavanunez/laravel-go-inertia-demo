package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "users", Run: users},
	{Name: "demo", Run: Demo},
}
