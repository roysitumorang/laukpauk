<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/push_notifications">Kirim Notifikasi</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/push_notifications">Push Notifikasi</a></li>
			<li class="breadcrumb-item active" aria-current="page">Kirim Notifikasi</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Kirim Notifikasi</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<form method="POST" action="/admin/push_notifications/create">
		<div class="mb-3">
			<label class="form-label fw-semibold">Dari</label>
			{{ currentUser.name }}
		</div>
		<div class="mb-3">
			<label class="form-label fw-semibold">Kepada</label>
			Role
			<select class="form-select" name="role_id" id="role_id">
				<option value="">Merchant + Buyer</option>
				{% for role in roles %}
					<option value="{{ role.id }}"{% if role.id == roleId %} selected{% endif %}>{{ role.name }} aja</option>
				{% endfor %}
			</select>
			Member
			<select class="form-select" name="user_id" id="user_id">
				<option value="">Semua Member</option>
				{% for user in users %}
					<option value="{{ user.id }}"{% if user.id == userId %} selected{% endif %}>{{ user.mobilePhone }} / {{ user.name }}</option>
				{% endfor %}
			</select>
		</div>
		<div class="mb-3">
			<label class="form-label fw-semibold">Judul</label>
			<input class="form-control" type="text" name="title" value="{{ notification.title }}" maxlength="200">
		</div>
		<div class="mb-3">
			<label class="form-label fw-semibold">Pesan</label>
			<textarea class="form-control" name="message" rows="10" maxlength="1024">{{ notification.message }}</textarea>
		</div>
		<div class="mb-3">
			<a type="button" class="btn btn-outline-secondary" href="/admin/push_notifications"><i class="fa-solid fa-chevron-left"></i> Kembali</a>
			<button type="submit" class="btn btn-primary"><i class="fa-solid fa-paper-plane"></i> Kirim</button>
		</div>
	</form>
	</div>
</div>
<script>
	let role_id = document.getElementById('role_id');
	role_id.onchange = () => {
		fetch('/admin/push_notifications/recipients' + (role_id.value ? '/role_id:' + role_id.value : ''), { credentials: 'include' }).then(response => {
			return response.text()
		}).then(payload => {
			let result = JSON.parse(payload), new_options = '<option value="">Semua Member</option>'
			result.forEach(item => {
				new_options += '<option value="' + item.id + '">' + item.mobilePhone + ' / ' + item.name + '</option>'
			})
			document.getElementById('user_id').innerHTML = new_options
		})
	}
</script>
