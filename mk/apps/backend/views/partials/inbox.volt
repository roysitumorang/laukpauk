<div class="dropdown">
	<button class="btn btn-success position-relative" type="button" data-bs-toggle="dropdown" aria-expanded="false" aria-label="Pesan">
		<i class="fa-solid fa-envelope"></i>
		{% if count(unreadMessages) %}
		<span class="position-absolute top-0 start-100 translate-middle badge rounded-pill text-bg-danger">{{ unreadMessages | count }}</span>
		{% endif %}
	</button>
	<div class="dropdown-menu dropdown-menu-end inbox-menu p-0">
		<div class="d-flex justify-content-between align-items-center px-3 py-2 border-bottom">
			<span class="fw-semibold">Pesan</span>
			<span class="badge text-bg-secondary">{{ unreadMessages | count }}</span>
		</div>
		<div class="list-group list-group-flush">
		{% for message in unreadMessages %}
			<a href="/admin/messages/show/{{ message.id }}" class="list-group-item list-group-item-action">
				<div class="fw-semibold text-truncate">{{ message.subject }}</div>
				<div class="small text-body-secondary text-truncate">{{ message.body }}</div>
			</a>
		{% elsefor %}
			<div class="list-group-item small text-body-secondary">Belum ada pesan baru</div>
		{% endfor %}
		</div>
		<div class="text-end px-3 py-2 border-top">
			<a href="/admin/messages" class="small">Tampilkan Semua</a>
		</div>
	</div>
</div>
<div class="dropdown">
	<button class="btn btn-success position-relative" type="button" data-bs-toggle="dropdown" aria-expanded="false" aria-label="Notifikasi">
		<i class="fa-solid fa-bell"></i>
		{% if count(unreadNotifications) %}
		<span class="position-absolute top-0 start-100 translate-middle badge rounded-pill text-bg-danger">{{ unreadNotifications | count }}</span>
		{% endif %}
	</button>
	<div class="dropdown-menu dropdown-menu-end inbox-menu p-0">
		<div class="d-flex justify-content-between align-items-center px-3 py-2 border-bottom">
			<span class="fw-semibold">Notifikasi</span>
			<span class="badge text-bg-secondary">{{ unreadNotifications | count }}</span>
		</div>
		<div class="list-group list-group-flush">
		{% for notification in unreadNotifications %}
			<button type="button" class="list-group-item list-group-item-action notification" data-id="{{ notification.id }}" data-target-url="{{ notification.adminTargetUrl }}">
				<div class="small text-body-secondary">{{ notification.createdAt }}</div>
				<div class="text-truncate">{{ notification.title }}</div>
			</button>
		{% elsefor %}
			<div class="list-group-item small text-body-secondary">Belum ada notifikasi</div>
		{% endfor %}
		</div>
		<div class="text-end px-3 py-2 border-top">
			<a href="/admin/notifications" class="small">Tampilkan Semua</a>
		</div>
	</div>
</div>
