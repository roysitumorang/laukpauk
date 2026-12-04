<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/messages">Kirim Pesan</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/messages">Semua Pesan</a></li>
			<li class="breadcrumb-item active" aria-current="page">Kirim Pesan</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Kirim Pesan</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<form method="POST" action="/admin/messages/create">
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
					<input type="text" name="recipients" value="" size="40"><br>
					<input type="checkbox" name="email_recipient">&nbsp;Kirim pesan ke email user<br>
					<input type="checkbox" name="send_to_all_users">&nbsp;Kirim pesan ini kepada semua member
				</td>
			</tr>
			<tr>
				<td>
					<b>Subject :</b><br>
					<input type="text" name="subject" value="{{ message.subject }}" size="60">
				</td>
			</tr>
			<tr>
				<td>
					<b>Pesan :</b><br>
					<textarea name="body" cols="80" rows="10">{{ message.body }}</textarea>
				</td>
			</tr>
			<tr>
				<td><button type="submit" class="btn btn-info">KIRIM</button></td>
			</tr>
		</table>
	</form>
	</div>
</div>
