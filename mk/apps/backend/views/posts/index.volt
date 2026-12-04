<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/posts">Konten</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Konten</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Konten</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<form method="POST" action="/admin/posts" enctype="multipart/form-data">
		<table class="table table-striped">
			{% for post in posts %}
			<tr>
				<td>{{ post.subject }} :</td>
				<td><textarea name="body[{{ post.id }}]" cols="70" rows="10" placeholder="{{ post.subject }}">{{ post.body }}</textarea></td>
			</tr>
			{% endfor %}
		</table>
		<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
	</form>
	</div>
</div>
