<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/mobile_notifications">Kirim Notifikasi</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/mobile_notifications">Notifikasi Mobile</a></li>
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
	<form method="POST" action="/mobile_notifications/create">
		<table class="table table-striped">
			<tr>
				<td>
					<b>Dari :</b><br>
					{{ currentUser.name }}
				</td>
			</tr>
			<tr>
				<td>
					<b>Kepada :</b><br>
					Member
					<select name="user_id" id="user_id">
						<option value="">Semua Member</option>
						{% for user in users %}
							<option value="{{ user.id }}"{% if user.id == userId %} selected{% endif %}>{{ user.mobilePhone }} / {{ user.name }}</option>
						{% endfor %}
					</select>
				</td>
			</tr>
			<tr>
				<td>
					<b>Judul :</b><br>
					<input type="text" name="title" value="{{ notification.title }}" size="50" maxlength="200">
				</td>
			</tr>
			<tr>
				<td>
					<b>Pesan :</b><br>
					<textarea name="message" cols="80" rows="10" maxlength="1024">{{ notification.message }}</textarea>
				</td>
			</tr>
			<tr>
				<td>
					<a type="button" class="btn btn-outline-secondary" href="/mobile_notifications"><i class="fa-solid fa-chevron-left"></i> Kembali</a>
					<button type="submit" class="btn btn-primary"><i class="fa-solid fa-paper-plane"></i> Kirim</button>
				</td>
			</tr>
		</table>
	</form>
	</div>
</div>
