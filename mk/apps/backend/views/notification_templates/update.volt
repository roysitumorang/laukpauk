<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/notification_templates/update/{{ notificationTemplate.id }}">Edit Template Notifikasi</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/notification_templates">Daftar Template Notifikasi</a></li>
			<li class="breadcrumb-item active" aria-current="page">Edit</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Edit Template Notifikasi</h2>
</div>
<div class="card-body">
		{{ partial('partials/form_notification_template', ['action': '/admin/notification_templates/update/' ~ notificationTemplate.id, 'notificationTemplate': notificationTemplate]) }}
	</div>
</div>
