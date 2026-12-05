use laravel::auth::{Authenticatable, RememberToken};
use laravel::hash::PasswordHash;
use laravel::model::{Faker, IntoCreate, create, factory, model};
use laravel::time::Timestamp;

#[model]
#[derive(Authenticatable)]
pub struct User {
    pub id: u64,
    pub name: String,
    pub email: String,
    pub email_verified_at: Option<Timestamp>,
    #[serde(skip)]
    pub password: Option<PasswordHash>,
    #[serde(skip)]
    pub remember_token: Option<RememberToken>,
    pub image: Option<String>,
    pub plain_email: Option<String>,
    pub hash: Option<String>,
    pub keycloak_id: Option<String>,
    pub created_at: Timestamp,
    pub updated_at: Timestamp,
}

#[factory(User)]
pub struct UserFactory;

impl UserFactory {
    fn definition(fake: &mut Faker) -> impl IntoCreate<User> {
        create!(User {
            name: fake.name(),
            email: fake.unique().email(),
            email_verified_at: laravel::now(),
        })
    }

    pub fn unverified(self) -> Self {
        self.state(|user, _| user.email_verified_at(None::<Timestamp>))
    }

    pub fn with_keycloak(self, keycloak_id: impl Into<String>) -> Self {
        let keycloak_id = keycloak_id.into();
        self.state(move |user, _| user.keycloak_id(keycloak_id.clone()))
    }

    pub fn with_hash(self, hash: impl Into<String>) -> Self {
        let hash = hash.into();
        self.state(move |user, _| user.hash(hash.clone()))
    }
}
